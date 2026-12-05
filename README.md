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

## Console

- Command names are case-insensitive. Keys, values and names are case-sensitive.
- `[brackets]` mark optional arguments. Optional arguments written as `name=value` (`ttl=`, `ks=`, `base=`) can appear in any order after the positional arguments.
- `ks` is to specify a keyspace and is optional on every data command. If omitted, the `default` keyspace is used. See [Keyspaces](#keyspaces).
- `min` and `max` of a range are **inclusive**. A range with `min > max` is rejected.
- `ttl` is a duration in the form {Natural Number Here}s/m/h (for example `30s`, `10m`, `2h`) after which the data is considered deleted.

### Session commands

| Command | Description |
|---|---|
| `USE <keyspace>` | Sets the keyspace used by all following commands. |
| `HELP [command]` | Lists all commands, or shows the syntax of one command. |
| `EXIT` | Closes all open iterators, flushes the engine cleanly and exits. |

### Point operations

| Operation | Parameters | Returns | Description |
|---|---|---|---|
| `PUT` | `key`, `value`, `[ttl]`, `[ks]` | none | Stores a value under a key. If the key already exists, the new value replaces the old one. With `ttl`, the record is treated as deleted once the time has passed. |
| `GET` | `key`, `[ks]` | `value` | Returns the value stored under a key, or reports that it was not found. |
| `DELETE` | `key`, `[ks]` | none | Logically deletes a key by writing a tombstone. |

```
> PUT user:alice "Alice Smith" ttl=10m
OK
> GET user:alice
Alice Smith
> DELETE user:alice
OK
> GET user:alice
(not found)
```

### Scans (paged results)

| Operation | Parameters | Returns | Description |
|---|---|---|---|
| `PREFIX_SCAN` | `prefix`, `pageNumber`, `pageSize`, `[ks]`  | list of `(key, value)` | Returns one page of the records whose key starts with `prefix`. |
| `RANGE_SCAN` | `min`, `max`, `pageNumber`, `pageSize`, `[ks]` | list of `(key, value)` | Returns one page of the records whose key lies in the given range. |

```
> PREFIX_SCAN user: 1 2
user:alice => Alice Smith
user:bob   => Bob Jones
Page 1 (2 records)
> PREFIX_SCAN user: 2 2
user:carol => Carol White
Page 2 (1 record)
> PREFIX_SCAN user: 3 2
(empty page)
```

- `pageNumber` starts at 1. `pageSize` must be at least 1.

### Iterators

| Operation | Parameters | Returns | Description |
|---|---|---|---|
| `PREFIX_ITERATE` | `prefix`, `[ks]` | iterator id | Creates an iterator over the records whose key starts with `prefix`. |
| `RANGE_ITERATE` | `min`, `max` | iterator id | Creates an iterator over the records whose key lies in the given range. |

An iterator supports two operations:

| Operation | Parameters | Description |
|---|---|---|
| `NEXT` | `[id]` | Returns the next record `(key, value)`, or an end signal when there are no more records. |
| `STOP` | `[id]` | Ends the iteration and releases the iterator. |

```
> PREFIX_ITERATE user:
Iterator 1 opened
> NEXT
user:alice => Alice Smith
> NEXT 1
user:bob => Bob Jones
> NEXT
(end of iterator)
> STOP 1
Iterator 1 closed
```

### Batch operations

| Operation | Parameters | Description |
|---|---|---|
| `BATCH_WRITE` | list of `(key, value)`, `[ttl]`, `[ks]` | Writes many records in one call. If `ttl` is given, it applies to every record in the batch. |
| `DELETE_RANGE` | `min`, `max`, `[ks]` | Deletes many keys in one call. |

Both are **transactional**: either every change is applied or none is.

```
BATCH_WRITE [ttl=<dur>] [ks=<name>]
<key> <value>
<key> <value>
END

DELETE_RANGE <min> <max> [ks=<name>]
```

```
> BATCH_WRITE ttl=1h
batch> user:alice "Alice Smith"
batch> user:bob "Bob Jones"
batch> END
OK (2 records written)
> DELETE_RANGE user:a user:b
OK (2 records deleted)
```

## Probabilistic types

Each structure lives under a **name** that the user chooses, inside a keyspace. Creating a structure whose name already exists, or using a name that does not exist, returns an error.

### BloomFilter

Estimates the presence of a datapoint in a set.

| Command | Parameters | Returns | Description |
|---|---|---|---|
| `BF_CREATE` | `name`, `expectedElements`, `falsePositiveRate`, `[ks]` | none | Creates a new filter. `falsePositiveRate` is between 0 and 1 (exclusive). |
| `BF_DELETE` | `name`, `[ks]` | none | Deletes the filter. |
| `BF_ADD` | `name`, `element`, `[ks]` | none | Adds an element. |
| `BF_HAS` | `name`, `element`, `[ks]` | `true` / `false` | `false` means definitely not added. `true` means probably added. |

```
BF_CREATE <name> <expected> <fpRate> [ks=<name>]
BF_DELETE <name> [ks=<name>]
BF_ADD <name> <element> [ks=<name>]
BF_HAS <name> <element> [ks=<name>]
```

### CountMinSketch

Estimates how many times each event occurred. The estimate is never lower than the true count.

| Command | Parameters | Returns | Description |
|---|---|---|---|
| `CMS_CREATE` | `name`, `epsilon`, `delta`, `[ks]` | none | Creates a new sketch. `epsilon` is the error margin, `delta` is the failure probability. |
| `CMS_DELETE` | `name`, `[ks]` | none | Deletes the sketch. |
| `CMS_ADD` | `name`, `event`, `[ks]` | none | Records one occurrence of an event. |
| `CMS_COUNT` | `name`, `event`, `[ks]` | number | Returns the estimated number of occurrences of the event. |

```
CMS_CREATE <name> <epsilon> <delta> [ks=<name>]
CMS_DELETE <name> [ks=<name>]
CMS_ADD <name> <event> [ks=<name>]
CMS_COUNT <name> <event> [ks=<name>]
```

### HyperLogLog

Estimates the number of distinct elements.

| Command | Parameters | Returns | Description |
|---|---|---|---|
| `HLL_CREATE` | `name`, `precision`, `[ks]` | none | Creates a new HyperLogLog. Higher `precision` is more accurate and uses more memory. |
| `HLL_DELETE` | `name`, `[ks]` | none | Deletes the instance. |
| `HLL_ADD` | `name`, `element`, `[ks]` | none | Adds an element. |
| `HLL_COUNT` | `name`, `[ks]` | number | Returns the estimated number of distinct elements. |

```
HLL_CREATE <name> <precision> [ks=<name>]
HLL_DELETE <name> [ks=<name>]
HLL_ADD <name> <element> [ks=<name>]
HLL_COUNT <name> [ks=<name>]
```

### SimHash

Fingerprints texts so that similar texts get similar fingerprints.

| Command | Parameters | Returns | Description |
|---|---|---|---|
| `SIMHASH_STORE` | `name`, `text`, `[ks]` | none | Computes the fingerprint of the text and stores it under `name`. |
| `SIMHASH_DISTANCE` | `nameA`, `nameB`, `[ks]` | number | Returns the Hamming distance between two stored fingerprints. Lower means more similar. |

```
SIMHASH_STORE <name> <text> [ks=<name>]
SIMHASH_DISTANCE <nameA> <nameB> [ks=<name>]
```

---

## Maintenance and data safety

| Command | Parameters | Returns | Description |
|---|---|---|---|
| `VALIDATE_MERKLE` | `sstable` | result | Validates the chosen SSTable. Reports whether its data was modified and in which blocks. |
| `SNAPSHOT_CREATE` | none | snapshot id | Creates an in-memory snapshot of the current state. Snapshots are not persisted. |
| `SNAPSHOT_GET` | `snapshotId`, `key`, `[keyspace]` | `value` | Reads the value a key had when the snapshot was taken. |
| `CHECKPOINT` | `directory` | none | Creates a point-in-time copy using hard links to the existing table files. Contents are not duplicated. |
| `BACKUP` | `directory`, `[baseBackup]` | none | Copies the entire content into the backup directory. With `baseBackup`, builds on an existing backup. |
| `INCREMENTAL_BACKUP` | `directory`, `[baseBackup]` | none | Copies only the files changed since the previous backup. With `baseBackup`, builds on an existing backup. |

```
VALIDATE_MERKLE <sstable>
SNAPSHOT_CREATE
SNAPSHOT_GET <id> <key> [ks=<name>]
CHECKPOINT <dir>
BACKUP <dir> [base=<dir>]
INCREMENTAL_BACKUP <dir> [base=<dir>]
```

---

# Performance Details