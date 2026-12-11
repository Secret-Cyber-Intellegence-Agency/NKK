//oooo   oooo oooo   oooo oooo   oooo
// 8888o  88   888  o88    888  o88
// 88 888o88   888888      888888
// 88   8888   888  88o    888  88o
//o88o    88  o888o o888o o888o o888o
//
// Author(s): Besttimegirl
// License: XLK V99.9 (c)
// Sector: Charlie

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	Name      = "NKK"
	Version   = "0.2.0"
	Developer = "XLK"
	License   = "XLK 99.9 - Charlie"
	Extension = ".nkk"

	// the compact one, same spec just smaller
	CompactExtension = ".nkt"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {

	if len(args) == 0 {
		help()
		return 0
	}

	switch args[0] {

	case "help", "--help", "-h":
		help()

	case "version", "--version", "-v":
		version()

	case "init":
		path := "project.nkk"

		if len(args) > 1 {
			path = args[1]
		}

		if len(args) > 2 {
			return failure(fmt.Errorf("usage: nkk init [file.nkk|file.nkt]"))
		}

		if err := initialize(path); err != nil {
			return failure(err)
		}

	case "read":

		if len(args) != 2 {
			return failure(fmt.Errorf("usage: nkk read <file>"))
		}

		if err := read(args[1]); err != nil {
			return failure(err)
		}

	case "validate":

		if len(args) != 2 {
			return failure(fmt.Errorf("usage: nkk validate <file>"))
		}

		if err := ValidateFile(args[1]); err != nil {
			return failure(err)
		}

	case "assess":

		if len(args) != 2 {
			return failure(fmt.Errorf("usage: nkk assess <file>"))
		}

		if err := AssessFile(args[1]); err != nil {
			return failure(err)
		}

	case "enforce":

		if len(args) != 2 {
			return failure(fmt.Errorf("usage: nkk enforce <file>"))
		}

		if err := EnforceDocumentFile(args[1]); err != nil {
			return failure(err)
		}

	case "format":

		if len(args) != 2 {
			return failure(fmt.Errorf("usage: nkk format <file>"))
		}

		if err := FormatFile(args[1]); err != nil {
			return failure(err)
		}

	case "export":

		// destination is optional, no destination = straight to stdout
		if len(args) < 3 || len(args) > 4 {
			return failure(fmt.Errorf(
				"usage: nkk export <file> <md|json|txt|nkk|nkt> [destination]",
			))
		}

		destination := ""

		if len(args) == 4 {
			destination = args[3]
		}

		if err := ExportFile(args[1], args[2], destination); err != nil {
			return failure(err)
		}

	default:
		return failure(fmt.Errorf("unknown command: %s", args[0]))
	}

	return 0
}

func version() {
	fmt.Printf("%s %s\n", Name, Version)
	fmt.Printf("Developed by %s\n", Developer)
	fmt.Printf("License: %s\n", License)
}

func help() {

	fmt.Printf("\n%s - Project Assessment Format\n", Name)
	fmt.Printf("Version: %s | Developed by %s\n\n", Version, Developer)

	fmt.Println("USAGE")
	fmt.Println("    nkk <command> [arguments]")

	fmt.Println("\nCOMMANDS")
	fmt.Println("    init       Initialize an NKK or NKT document")
	fmt.Println("    read       Read a document")
	fmt.Println("    validate   Validate a document")
	fmt.Println("    assess     Assess the project around a document")
	fmt.Println("    enforce    Run only the $Enforce checks")
	fmt.Println("    format     Print a document in its standard layout")
	fmt.Println("    export     Export a document (md, json, txt, nkk, nkt)")
	fmt.Println("    version    Display version information")
	fmt.Println("    help       Display available commands")

	fmt.Println("\nFILES")
	fmt.Println("    .nkk       Standard document")
	fmt.Println("    .nkt       Compact document")

	fmt.Println()
}

func initialize(path string) error {

	if err := checkExtension(path); err != nil {
		return err
	}

	template := `<NKK>

$Project:{

    Name: Untitled
    Developer:
    Version: 0.1.0
    Status: Development
    License:

}

$Languages:{

    Primary:
    Secondary:

}

$Rules:{

    /

}

$Requirements:{

    /

}

$Objectives:{

    /

}

$Assessment:{

    Security:
    Testing:
    Documentation:

}

</NKK>
`

	// nkt already had its own template sitting in nkt.go doing nothing lol
	if isCompact(path) {
		template = nktTemplate
	}

	// O_EXCL so init never nukes a doc that already exists
	file, err := os.OpenFile(
		path,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0644,
	)

	if err != nil {
		return err
	}

	_, writeErr := file.WriteString(template)
	closeErr := file.Close()

	if writeErr != nil {
		return writeErr
	}

	if closeErr != nil {
		return closeErr
	}

	fmt.Printf("[NKK] Created: %s\n", path)

	return nil
}

func read(path string) error {

	if err := checkExtension(path); err != nil {
		return err
	}

	data, err := os.ReadFile(path)

	if err != nil {
		return err
	}

	fmt.Print(string(data))

	return nil
}

// this used to only let .nkk thru, so every .nkt got bounced before the parser even saw it
func checkExtension(path string) error {

	extension := filepath.Ext(path)

	if !strings.EqualFold(extension, Extension) &&
		!strings.EqualFold(extension, CompactExtension) {

		return fmt.Errorf(
			"expected a %s or %s file: %s",
			Extension,
			CompactExtension,
			path,
		)
	}

	return nil
}

func isCompact(path string) bool {
	return strings.EqualFold(filepath.Ext(path), CompactExtension)
}

func failure(err error) int {
	fmt.Fprintf(os.Stderr, "[NKK ERROR] %v\n", err)
	return 1
}
