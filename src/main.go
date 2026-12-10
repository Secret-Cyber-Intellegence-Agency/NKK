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
	Version   = "0.1.0"
	Developer = "XLK"
	License   = "XLK 99.9 - Charlie"
	Extension = ".nkk"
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

		if err := initialize(path); err != nil {
			return failure(err)
		}

	case "read":

		if len(args) != 2 {
			return failure(fmt.Errorf("usage: nkk read <file.nkk>"))
		}

		if err := read(args[1]); err != nil {
			return failure(err)
		}

	case "validate":

		if len(args) != 2 {
			return failure(fmt.Errorf(
				"usage: nkk validate <file.nkk>",
			))
		}

		if err := ValidateFile(args[1]); err != nil {
			return failure(err)
		}

	case "assess":

		if len(args) != 2 {
			return failure(fmt.Errorf(
				"usage: nkk assess <file.nkk>",
			))
		}

		if err := AssessFile(args[1]); err != nil {
			return failure(err)
		}

	case "export", "format":
		return failure(fmt.Errorf(
			"command '%s' is not implemented yet", args[0],
		))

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
	fmt.Println("    init       Initialize an NKK document")
	fmt.Println("    read       Read an NKK document")
	fmt.Println("    version    Display version information")
	fmt.Println("    help       Display available commands")

	fmt.Println("\nRESERVED")
	fmt.Println("    validate   Validate an NKK document")
	fmt.Println("    assess     Assess a project")
	fmt.Println("    export     Export an NKK document")
	fmt.Println("    format     Format an NKK document")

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

func checkExtension(path string) error {

	if !strings.EqualFold(filepath.Ext(path), Extension) {
		return fmt.Errorf("expected a %s file: %s", Extension, path)
	}

	return nil
}

func failure(err error) int {
	fmt.Fprintf(os.Stderr, "[NKK ERROR] %v\n", err)
	return 1
}

// r
