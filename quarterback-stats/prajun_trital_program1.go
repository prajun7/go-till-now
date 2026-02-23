// ============================================================
// Program:  prajun_trital_program1.go
// Author:   Prajun Trital
// Course:   CS524 - Programming Languages SP26
// Date:     Feb 18, 2026
// Environment: VS Code, Terminal, go1.26.0 darwin/arm64, macOS
// To run the program: go run prajun_trital_program1.go
// Description:
//   This program reads quarterback statistics from a user-specified
//   input file, computes each player's passer rating and completion
//   percentage, then prints a formatted report sorted by last name.
// ============================================================

package main // Every Go program starts with a package declaration.
             // The special name "main" tells Go this is an executable program.

// "import" brings in standard library packages we need.
import (
	"bufio"   // buffered I/O - used for reading the file line by line
	"fmt"     // formatted I/O - used for printing and reading user input
	"os"      // operating system interface - used to open/close files
	"sort"    // sorting utilities
	"strconv" // string-to-number conversions (like parseInt in Java)
	"strings" // string manipulation (split, trim, etc.)
)

// ============================================================
// In Go, a "struct" is how we group related data together.
// It is similar to a class (without methods) in Java/C++.
// This struct represents one quarterback and all his stats.
// ============================================================
type Quarterback struct {
	firstName    string  // player's first name
	lastName     string  // player's last name
	completions  int     // number of completed passes
	attempts     int     // number of pass attempts
	yards        int     // passing yards
	touchdowns   int     // touchdown passes
	interceptions int    // interceptions thrown
	passerRating float64 // computed passer rating
	compPercent  float64 // computed completion percentage
}

// ============================================================
// computeStats calculates the passer rating and completion %
// for a given quarterback and stores the results back in the struct.
//
// In Go, we pass a POINTER to the struct using "*Quarterback".
// The "*" means "I want to modify the original, not a copy."
// We use "qb." to access fields (like "this." in Java).
// ============================================================
func computeStats(qb *Quarterback) {

	// Cast integers to float64 for division.
	// In Go, integer/integer = integer (like C), so we must convert first.
	comp := float64(qb.completions)
	att  := float64(qb.attempts)
	yds  := float64(qb.yards)
	tds  := float64(qb.touchdowns)
	intercepts  := float64(qb.interceptions)

	// Completion percentage: completions divided by attempts
	qb.compPercent = comp / att

	// Passer rating formula - four intermediate values
	value1 := (comp / att - 0.3) * 5
	value2 := (yds / att - 3) * 0.25
	value3 := (tds / att) * 20
	value4 := (0.095 - intercepts / att) / 0.04

	// Final passer rating: sum of the four values divided by 6, times 100
	qb.passerRating = ((value1 + value2 + value3 + value4) / 6) * 100
}

// ============================================================
// readPlayers opens the file and reads all quarterback records.
//
// Return types in Go come AFTER the function parameters.
// This function returns a slice ([]Quarterback) and an error.
// Returning an error is idiomatic Go - it lets the caller decide
// what to do if something goes wrong.
// ============================================================
func readPlayers(filename string) ([]Quarterback, error) {

	// os.Open tries to open the file. Go functions often return
	// two values: the result AND an error. "err" will be nil if
	// everything is fine.
	file, err := os.Open(filename)
	if err != nil {
		// If err is not nil, something went wrong - return the error
		// up to the caller. "nil" here means "no slice to return."
		return nil, err
	}
	// "defer" schedules file.Close() to run when this function exits.
	// It's like a "finally" block - ensures we always close the file.
	defer file.Close()

	// A "slice" in Go is a dynamic list, similar to ArrayList in Java.
	// "[]Quarterback{}" creates an empty slice of Quarterback structs.
	var players []Quarterback

	// bufio.NewScanner wraps the file so we can read it line by line.
	scanner := bufio.NewScanner(file)

	// scanner.Scan() reads the next line. It returns false when the
	// file ends - just like hasNext() in Java's Scanner.
	for scanner.Scan() {
		line := scanner.Text() // Get the current line as a string

		// strings.Fields splits the line by whitespace and returns a slice
		// of strings. e.g. "Josh Allen 307 483" -> ["Josh","Allen","307","483"]
		fields := strings.Fields(line)

		// Make sure we have exactly 7 fields (firstname, lastname, + 5 stats)
		if len(fields) != 7 {
			continue // skip malformed lines
		}

		// strconv.Atoi converts a string to an integer ("Atoi" = ASCII to int).
		// We use "_" to discard the error since the assignment guarantees clean data.
		completions,  _ := strconv.Atoi(fields[2])
		attempts,     _ := strconv.Atoi(fields[3])
		yards,        _ := strconv.Atoi(fields[4])
		touchdowns,   _ := strconv.Atoi(fields[5])
		interceptions,_ := strconv.Atoi(fields[6])

		// Build a Quarterback struct using field-name syntax.
		// This is like calling a constructor in Java.
		qb := Quarterback{
			firstName:     fields[0],
			lastName:      fields[1],
			completions:   completions,
			attempts:      attempts,
			yards:         yards,
			touchdowns:    touchdowns,
			interceptions: interceptions,
		}

		// Compute passer rating and completion % for this player.
		// We pass "&qb" (the ADDRESS of qb) so the function can modify it.
		computeStats(&qb)

		// "append" adds an element to a slice - like ArrayList.add() in Java.
		players = append(players, qb)
	}

	// Return the filled slice and nil (meaning no error occurred)
	return players, nil
}

// ============================================================
// findHighestRating returns a pointer to the player with the
// best passer rating in the slice.
//
// "*Quarterback" as a return type means we return a pointer
// (a memory address) to a Quarterback, not a copy of one.
// ============================================================
func findHighestRating(players []Quarterback) *Quarterback {
	best := &players[0] // Start by assuming the first player is best

	// Range over the slice. "i" is the index, "p" is a copy of each element.
	// We use index access (&players[i]) to get a real pointer, not a copy.
	for i := range players {
		if players[i].passerRating > best.passerRating {
			best = &players[i]
		}
	}
	return best
}

// ============================================================
// printReport prints the formatted report to the screen.
// ============================================================
func printReport(players []Quarterback) {

	// Sort the slice by last name, then first name.
	// sort.Slice takes the slice and a "less" function that compares two elements.
	// "i" and "j" are indices - Go will call this function repeatedly to sort.
	sort.Slice(players, func(i, j int) bool {
		// If last names are equal, sort by first name
		if players[i].lastName == players[j].lastName {
			return players[i].firstName < players[j].firstName
		}
		return players[i].lastName < players[j].lastName
	})

	// Find the player with the highest rating for the summary line
	best := findHighestRating(players)

	// Print the header block
	fmt.Println()
	fmt.Printf("QUARTERBACK REPORT --- %d PLAYERS FOUND IN FILES\n", len(players))
	fmt.Printf("HIGHEST PASSER RATING - %s, %s\n", best.lastName, best.firstName)
	fmt.Println()

	// Print the column headers
	// %-20s means left-align a string in a field 20 characters wide
	fmt.Printf("  %-20s     : Rating  Comp%%\n", "PLAYER NAME(s)")
	fmt.Println("-------------------------------------------")

	// Loop through each player and print a formatted line
	for _, p := range players {
		// "Last, First" name format
		name := fmt.Sprintf("%s, %s", p.lastName, p.firstName)

		// fmt.Printf format codes:
		//   %-24s  = left-aligned string, 24 chars wide
		//   %5.1f  = float, 5 chars wide total, 1 decimal place
		//   %5.1f  = same for completion percentage (multiply by 100 for %)
		fmt.Printf("  %-24s : %5.1f  %5.1f\n",
			name,
			p.passerRating,
			p.compPercent * 100) // Convert ratio to percentage (e.g. 0.636 -> 63.6)
	}
}

// ============================================================
// main() is the entry point of every Go program - like main() in C/Java.
// ============================================================
func main() {

	// Print the welcome banner
	fmt.Println("Welcome to the passer rating test program")
	fmt.Println()

	// Prompt user for the file name.
	// We declare "filename" as a string variable using "var".
	var filename string
	fmt.Print("Enter the name of your input file: ")

	// fmt.Scan reads a single whitespace-delimited token from stdin.
	// "&filename" passes the address of filename so Scan can store the result.
	fmt.Scan(&filename)

	// Read all players from the file
	players, err := readPlayers(filename)
	if err != nil {
		// If the file couldn't be opened, print the error and exit.
		// os.Exit(1) terminates the program with a non-zero error code.
		fmt.Printf("Error opening file: %v\n", err)
		os.Exit(1)
	}

	// Print the full report
	printReport(players)

	fmt.Println()
	fmt.Println("End of Program 1")
}