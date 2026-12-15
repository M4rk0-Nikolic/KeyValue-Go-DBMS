package db

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func RunConsole() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")

		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if !HandleCommand(line){
			return
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input.")
	}
}

func HandleCommand(line string) bool {
	parts := strings.Fields(line)
	if len(parts) == 0 {
		return true
	}

	command := strings.ToUpper(parts[0])
	args := parts[1:]
	fmt.Println(args)

	switch command {
		case "PUT":

		case "GET":
			
		case "DELETE":
			
		case "PREFIX_SCAN":
			
		case "RANGE_SCAN":
			
		case "PREFIX_ITERATE":
			
		case "RANGE_ITERATE":
			
		case "NEXT":
			
		case "STOP":
			
		case "BATCH_WRITE":
			
		case "DELETE_RANGE":
			
		case "BF_CREATE":
			
		case "BF_DELETE":
			
		case "BF_ADD":
			
		case "BF_HAS":
			
		case "CMS_CREATE":
			
		case "CMS_DELETE":
			
		case "CMS_ADD":
			
		case "CMS_COUNT":
			
		case "HLL_CREATE":
			
		case "HLL_DELETE":
			
		case "HLL_ADD":
			
		case "HLL_COUNT":
			
		case "SIMHASH_STORE":
			
		case "SIMHASH_DISTANCE":
			
		case "VALIDATE_MERKLE":
			
		case "SNAPSHOT_CREATE":
			
		case "SNAPSHOT_GET":
			
		case "CHECKPOINT":
			
		case "BACKUP":
			
		case "INCREMENTAL_BACKUP":
			
		case "USE":

		case "HELP":

		case "EXIT":

		default:

		return true
	}
	return false
}