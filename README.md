# Key Value DataBase Managment System written in Golang
Written for linux and other POSIX or POSIX-compliant operating systems. Optimized for large amounts of write operations therefore poorer for read heavy applications.
All Docker configuration files (`Dockerfile`, `docker-compose.yml`, `.dockerignore`) can be found in the root directory. `configuration.yml` allows for changes to the behaviour of the system.

# Usage and configuration
In `console` mode the engine reads commands from standard input:

```text
PUT <key> <value>
GET <key>
DELETE <key>
PREFIX_SCAN <prefix> <pageNumber> <pageSize>
RANGE_SCAN <min> <max> <pageNumber> <pageSize>
PREFIX_ITERATE <prefix>     # then: next / stop
RANGE_ITERATE <min> <max>   # then: next / stop
```

The following is configurable:

```yaml
Mode: "console" # Can be "server" to listen on some port
BlockManager:
  BlockSizeInKB: 0 # Must be 4, 8 or 16
  BlockCacheSize: 0
WAL:
  LengthOfSegInBlocks: 0
SStable:
  SummarySparcity: 0
Memtable:
  MaxSizeInKB: 0
  MaxAmountOfEntries: 0
  AmountOfMemtablesInMemory: 0
Cache:
  SizeInKB: 0
DataCopies:
  BackupUsed: ""
TokenBucket:
  NumberOfTokens: 0
  ResetIntervalInMs: 0
```

In `server` mode the engine speaks over a localhost port


# Implementation Details
- Memtables 
- Segmented WAL
- SSTables with their respective parts (compression, data, index, summary, filter ...)
- LSM tree
- Probabalistic data structures

# Supported Operations
### Point operations

| Operation | Parameters | Returns | Description |
|---|---|---|---|
| `PUT` | `key`, `value` | none | Stores a value under a key. If the key already exists, the new value replaces the old one. |
| `GET` | `key` | `value` | Returns the value stored under a key, or reports that it was not found. A deleted key counts as not found. |
| `DELETE` | `key` | none | Logically deletes a key by writing a tombstone. The data is physically removed later, during compaction. |

### Scans (paged results)

| Operation | Parameters | Returns | Description |
|---|---|---|---|
| `PREFIX_SCAN` | `prefix`, `pageNumber`, `pageSize` | list of `(key, value)` | Returns one page of the records whose key starts with `prefix`. |
| `RANGE_SCAN` | `range` (min key, max key), `pageNumber`, `pageSize` | list of `(key, value)` | Returns one page of the records whose key lies in the given range. |

### Iterators

| Operation | Parameters | Returns | Description |
|---|---|---|---|
| `PREFIX_ITERATE` | `prefix` | iterator | Creates an iterator over the records whose key starts with `prefix`. |
| `RANGE_ITERATE` | `range` (min key, max key) | iterator | Creates an iterator over the records whose key lies in the given range. |

An iterator supports `next` (returns the next record) and `stop` (releases the iterator).

### Batch operations

| Operation | Parameters | Description |
|---|---|---|
| `BATCH_WRITE` | list of `(key, value)` | Writes many records in one call. Either all of them are applied or none. |
| `BATCH_DELETE` | list of keys | Deletes many keys in one call. Either all of them are applied or none. |

### Notes

- Results of scans and iterators are sorted by key in ascending order.
- Deleted records are never returned, and expired records are skipped as well.
- `pageNumber` starts at 1. `pageSize` is the maximum number of records per page.
- A scan gives you a single page per call. An iterator reads one record at a time and doesn't need a page size, which makes it better for large result sets.

### Dev Notes
- Still need to implement **Keyspaces** + **TTL** + **Operations with probabalistic structures** which will expand the set of operations.
- Most of the Supported Operations README was AI generated.

# Performance Details