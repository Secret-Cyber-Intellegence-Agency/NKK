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
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type Document struct {
	Path     string
	Sections []Section
}

type Section struct {
	Name       string
	Properties []Property
	Entries    []string
	Line       int
}

type Property struct {
	Key   string
	Value string
	Line  int
}

func ParseFile(path string) (*Document, error) {

	if err := checkExtension(path); err != nil {
		return nil, err
	}

	file, err := os.Open(path)

	if err != nil {
		return nil, err
	}

	defer file.Close()

	var document *Document

	if isCompact(path) {

		document, err = ParseNKT(file)

	} else {

		document, err = Parse(file)
	}

	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	document.Path = path

	return document, nil
}

func Parse(reader io.Reader) (*Document, error) {

	document := &Document{}
	scanner := bufio.NewScanner(reader)

	scanner.Buffer(make([]byte, 4096), 1024*1024)

	var current *Section

	started := false
	closed := false
	lineNumber := 0

	for scanner.Scan() {

		lineNumber++

		line := strings.TrimSpace(scanner.Text())

		if lineNumber == 1 {
			line = strings.TrimSpace(
				strings.TrimPrefix(line, "\uFEFF"),
			)
		}

		if line == "" {
			continue
		}

		if closed {
			return nil, parseError(
				lineNumber,
				"unexpected content after </NKK>",
			)
		}

		if !started {

			if line != "<NKK>" {
				return nil, parseError(
					lineNumber,
					"expected <NKK>",
				)
			}

			started = true
			continue
		}

		if line == "</NKK>" {

			if current != nil {
				return nil, parseError(
					lineNumber,
					"unclosed section: "+current.Name,
				)
			}

			closed = true
			continue
		}

		if current == nil {

			if !strings.HasPrefix(line, "$") ||
				!strings.HasSuffix(line, ":{") {

				return nil, parseError(
					lineNumber,
					"expected section declaration",
				)
			}

			name := strings.TrimSpace(
				line[1 : len(line)-2],
			)

			if !validIdentifier(name) {
				return nil, parseError(
					lineNumber,
					"invalid section name",
				)
			}

			current = &Section{
				Name: name,
				Line: lineNumber,
			}

			continue
		}

		if line == "}" {

			document.Sections = append(
				document.Sections,
				*current,
			)

			current = nil
			continue
		}

		if strings.HasPrefix(line, "/") {

			entry := strings.TrimSpace(line[1:])

			if entry != "" {
				current.Entries = append(
					current.Entries,
					entry,
				)
			}

			continue
		}

		key, value, found := strings.Cut(line, ":")

		if !found {
			return nil, parseError(
				lineNumber,
				"expected property or declaration",
			)
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		if key == "" {
			return nil, parseError(
				lineNumber,
				"property name cannot be empty",
			)
		}

		current.Properties = append(
			current.Properties,
			Property{
				Key:   key,
				Value: value,
				Line:  lineNumber,
			},
		)
	}

	if err := scanner.Err(); err != nil {
		return nil, scanError(err, lineNumber)
	}

	if current != nil {
		return nil, parseError(
			current.Line,
			"unclosed section: "+current.Name,
		)
	}

	if !started {
		return nil, fmt.Errorf("empty NKK document")
	}

	if !closed {
		return nil, fmt.Errorf("missing </NKK>")
	}

	return document, nil
}

func validIdentifier(value string) bool {

	if value == "" {
		return false
	}

	for index, character := range value {

		letter := character >= 'a' && character <= 'z' ||
			character >= 'A' && character <= 'Z'

		number := character >= '0' && character <= '9'

		if index == 0 {

			if !letter && character != '_' {
				return false
			}

		} else if !letter && !number && character != '_' {
			return false
		}
	}

	return true
}

func parseError(line int, message string) error {
	return fmt.Errorf("line %d: %s", line, message)
}

// case doesnt matter here bc the validator already treats $project n $Project as the same section,
// before this "$project" passed the dupe check but then "Project is missing" lmao
func (document *Document) GetSection(name string) *Section {

	for index := range document.Sections {

		if strings.EqualFold(document.Sections[index].Name, name) {
			return &document.Sections[index]
		}
	}

	return nil
}

func (section *Section) Get(key string) (string, bool) {

	for _, property := range section.Properties {

		if strings.EqualFold(property.Key, key) {
			return property.Value, true
		}
	}

	return "", false
}

// bufio just says "token too long" n gives no line, which tells u nothing.
// the scanner dies on the line AFTER the last one it counted, so +1
func scanError(err error, lineNumber int) error {

	if errors.Is(err, bufio.ErrTooLong) {
		return parseError(
			lineNumber+1,
			"line exceeds the 1 MB limit",
		)
	}

	return err
}
