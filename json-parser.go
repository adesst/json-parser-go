package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type Json_Obj struct {
	Dict    string
	valType string
	strVal  string
	intVal  int
	arrVal  []Json_Obj
}

func how_to() {
	fmt.Println("Json Reader v0.1")
	fmt.Println(" ")
	fmt.Println("========================================")
	fmt.Println("Read file source")
	fmt.Println("Usage: ./json-parser -t file -i <path to file>")
	fmt.Println("========================================")
	fmt.Println(" ")
	fmt.Println("========================================")
	fmt.Println("Read stdin or pipe source")
	fmt.Println("Usage: ./json-parser -t stdin ")
	fmt.Println("========================================")
}

func main() {
	tmp := [2]Json_Obj{
		{Dict: "Hello"},
		{Dict: "World"},
	}

	limit := len(tmp)
	for i := 0; i < limit; i++ {
		fmt.Println(tmp[i].Dict)
	}

	/**
	 *
	 * Check Args
	 *
	 */
	if len(os.Args) < 2 {
		how_to()
		return
	}

	// check args
	limit = len(os.Args)
	isMode := 0
	filenameIn := ""
	operationMode := "UNK"
	for i := 0; i < limit; i++ {
		fmt.Printf("Args[%d] : %s\n", i, os.Args[i])
		if isMode == 0 {
			if os.Args[i] == "-t" {
				// type
				if os.Args[i+1] == "file" {
					operationMode = "file"
				} else {
					operationMode = "stdin"
				}

				isMode = 1
			}

			if operationMode == "file" && os.Args[i] == "-i" {
				filenameIn = os.Args[i+1]
				isMode = 1
			}
		} else if isMode == 1 {
			isMode = 0
		}
	}

	extractedVal := []string{}
	if operationMode == "file" && filenameIn != "" {
		file, err := os.Open(filenameIn)
		if err != nil {
			log.Fatal(err)
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			extractedVal = append(extractedVal, scanner.Text())
		}

		if err := scanner.Err(); err != nil {
			log.Fatal(err)
		}

		for idx, val := range extractedVal {
			fmt.Printf("Row[%i] => %s \n", idx, val)
		}
	} else {
		errStr := fmt.Sprintf("Type is %s and Filenane is %s", operationMode, filenameIn)
		log.Fatal(errStr)
		log.Fatal("Unknown Operation!")
	}

	/**
	  The Guide:
	  1. Understand the JSON Grammar

	  JSON is built on a simple recursive grammar. Every valid JSON document is a single <value>, which can be one of six types:
	  • Object. Unordered key-value pairs wrapped in {}. Keys must be double-quoted strings, separated from values by : and from other pairs by ,.
	  • Array. An ordered list of values wrapped in [] and separated by ,.
	  • String. Characters enclosed in double quotes " (handling escape sequences like \", \n, and \uXXXX).
	  • Number. Integers, floats, or scientific notation (e.g., -42, 3.14, 1e10).
	  • Boolean. Literal true or false.
	  • Null. Literal null.

	  2. Stage 1: Lexical Analysis (Lexer / Tokenizer)

	  The lexer scans the raw input string character by character, ignores insignificant whitespace, and converts raw text into a flat list of tokens.
	  • Structural tokens. {, }, [, ], :, ,
	  • Value tokens. Strings (with quotes stripped and escapes resolved), numbers (converted to numeric types), booleans, and null.

	  3. Stage 2: Syntactic Analysis (Recursive Descent Parser)

	  The parser consumes the token list and builds native data structures (such as dictionaries/maps and lists/arrays). Because JSON objects and arrays can contain other objects and arrays, recursive descent is the cleanest approach:
	  1. parse_value(). Peeks at the current token and dispatches to the right handler ({ calls parse_object(), [ calls parse_array(), and primitives return directly).
	  2. parse_object(). Consumes {, loops through "key" : value pairs separated by commas (calling parse_value() recursively for each value), and stops at }.
	  3. parse_array(). Consumes [, loops through elements (calling parse_value() recursively for each item) separated by commas, and stops at ].
	*/
}
