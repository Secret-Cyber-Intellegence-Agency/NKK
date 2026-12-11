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
	"fmt"
	"io"
	"strings"
)

type NKTField struct {
	Section string
	Key     string
}

var nktFields = map[string]NKTField{
	"Name":        {"Project", "Name"},
	"Developer":   {"Project", "Developer"},
	"Version":     {"Project", "Version"},
	"Status":      {"Project", "Status"},
	"License":     {"Project", "License"},
	"Sector":      {"Project", "Sector"},
	"Revision":    {"Project", "Revision"},
	"Description": {"Project", "Description"},
	"Language":    {"Languages", "Primary"},
	"Secondary":   {"Languages", "Secondary"},
	"Storage":     {"Languages", "Storage"},
	"Allowed":     {"Languages", "Allowed"},
}

const nktTemplate = `<NKT>

$Name: Untitled
$Developer:
$Version: 0.1.0
$Language: Go
$License:

$Rules:
    / Establish development standards.

$Objectives:
    / Define project objectives.

</NKT>
`

func ParseNKT(reader io.Reader) (*Document, error) {

	document := &Document{}
	scanner := bufio.NewScanner(reader)

	scanner.Buffer(make([]byte, 4096), 1024*1024)

	implicit := make(map[string]int)

	current := -1
	lineNumber := 0

	started := false
	closed := false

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
				"unexpected content after </NKT>",
			)
		}

		if !started {

			if line != "<NKT>" {
				return nil, parseError(
					lineNumber,
					"expected <NKT>",
				)
			}

			started = true
			continue
		}

		if line == "</NKT>" {
			closed = true
			continue
		}

		if strings.HasPrefix(line, "$") {

			key, value, found := strings.Cut(line[1:], ":")

			key = strings.TrimSpace(key)
			value = strings.TrimSpace(value)

			if !found || !validIdentifier(key) {
				return nil, parseError(
					lineNumber,
					"invalid NKT declaration",
				)
			}

			if value == "{" {
				return nil, parseError(
					lineNumber,
					"NKT does not use section braces",
				)
			}

			if field, exists := nktFields[key]; exists {

				addNKTProperty(
					document,
					implicit,
					field.Section,
					field.Key,
					value,
					lineNumber,
				)

				current = -1
				continue
			}

			if value != "" {

				addNKTProperty(
					document,
					implicit,
					"Project",
					key,
					value,
					lineNumber,
				)

				current = -1
				continue
			}

			document.Sections = append(
				document.Sections,
				Section{
					Name: key,
					Line: lineNumber,
				},
			)

			current = len(document.Sections) - 1
			continue
		}

		if current == -1 {
			return nil, parseError(
				lineNumber,
				"expected an NKT declaration",
			)
		}

		section := &document.Sections[current]

		if strings.HasPrefix(line, "/") {

			entry := strings.TrimSpace(line[1:])

			if entry != "" {
				section.Entries = append(
					section.Entries,
					entry,
				)
			}

			continue
		}

		key, value, found := strings.Cut(line, ":")

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		if !found || key == "" || line == "}" {
			return nil, parseError(
				lineNumber,
				"invalid NKT property",
			)
		}

		section.Properties = append(
			section.Properties,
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

	if !started {
		return nil, fmt.Errorf("empty NKT document")
	}

	if !closed {
		return nil, fmt.Errorf("missing </NKT>")
	}

	return document, nil
}

func addNKTProperty(
	document *Document,
	implicit map[string]int,
	section string,
	key string,
	value string,
	line int,
) {

	index, exists := implicit[section]

	if !exists {

		document.Sections = append(
			document.Sections,
			Section{
				Name: section,
				Line: line,
			},
		)

		index = len(document.Sections) - 1
		implicit[section] = index
	}

	document.Sections[index].Properties = append(
		document.Sections[index].Properties,
		Property{
			Key:   key,
			Value: value,
			Line:  line,
		},
	)
}

func FormatNKT(document *Document) string {

	var output strings.Builder

	output.WriteString("<NKT>\n\n")

	for _, section := range document.Sections {

		if canFlattenNKT(section) {

			for _, property := range section.Properties {

				name, _ := flatNKTName(section, property)

				fmt.Fprintf(
					&output,
					"$%s: %s\n",
					name,
					property.Value,
				)
			}

			output.WriteString("\n")
			continue
		}

		fmt.Fprintf(
			&output,
			"$%s:\n",
			section.Name,
		)

		for _, property := range section.Properties {

			fmt.Fprintf(
				&output,
				"    %s: %s\n",
				property.Key,
				property.Value,
			)
		}

		for _, entry := range section.Entries {

			fmt.Fprintf(
				&output,
				"    / %s\n",
				entry,
			)
		}

		output.WriteString("\n")
	}

	output.WriteString("</NKT>\n")

	return output.String()
}

func nktFieldName(section, key string) string {

	for name, field := range nktFields {

		if field.Section == section &&
			field.Key == key {

			return name
		}
	}

	return ""
}

func canFlattenNKT(section Section) bool {

	if section.Name != "Project" &&
		section.Name != "Languages" {

		return false
	}

	if len(section.Entries) != 0 ||
		len(section.Properties) == 0 {

		return false
	}

	for _, property := range section.Properties {

		if _, ok := flatNKTName(section, property); !ok {

			return false
		}
	}

	return true
}

// works out what $Name a property gets when its section is written flat.
// ParseNKT drops any unknown "$Key: value" into Project, so custom Project
// props can go flat too, before this one $Owner: Bob made the whole Project
// block fall back to the long form for no reason
func flatNKTName(section Section, property Property) (string, bool) {

	if name := nktFieldName(section.Name, property.Key); name != "" {
		return name, true
	}

	// empty value cant go flat, "$Key:" w nothing after it parses as a new section.
	// n a key that IS an nkt field (like Language) would get sent to the wrong section
	if section.Name == "Project" &&
		property.Value != "" &&
		validIdentifier(property.Key) {

		if _, taken := nktFields[property.Key]; !taken {
			return property.Key, true
		}
	}

	return "", false
}
