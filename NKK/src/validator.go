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
	"strings"
)

type ValidationError struct {
	Line    int
	Section string
	Message string
}

type ValidationResult struct {
	Errors   []ValidationError
	Warnings []ValidationError
}

func Validate(document *Document) ValidationResult {

	result := ValidationResult{}

	if document == nil {
		result.AddError(0, "", "document does not exist")
		return result
	}

	sections := make(map[string]int)

	for _, section := range document.Sections {

		name := strings.ToLower(section.Name)

		if previous, exists := sections[name]; exists {

			result.AddError(
				section.Line,
				section.Name,
				fmt.Sprintf(
					"duplicate section; originally declared on line %d",
					previous,
				),
			)

		} else {
			sections[name] = section.Line
		}

		validateSection(section, &result)
	}

	validateRequired(document, &result)

	return result
}

func validateSection(
	section Section,
	result *ValidationResult,
) {

	properties := make(map[string]int)

	for _, property := range section.Properties {

		key := strings.ToLower(property.Key)

		if previous, exists := properties[key]; exists {

			result.AddError(
				property.Line,
				section.Name,
				fmt.Sprintf(
					"duplicate property '%s'; originally declared on line %d",
					property.Key,
					previous,
				),
			)

		} else {
			properties[key] = property.Line
		}

		if strings.HasPrefix(property.Key, "$") &&
			property.Value == "{" {

			result.AddError(
				property.Line,
				section.Name,
				"nested sections are not supported",
			)
		}
	}

	if len(section.Properties) == 0 &&
		len(section.Entries) == 0 {

		result.AddWarning(
			section.Line,
			section.Name,
			"section is empty",
		)
	}
}

func validateRequired(
	document *Document,
	result *ValidationResult,
) {

	required := []struct {
		Section    string
		Properties []string
	}{
		{
			Section:    "Project",
			Properties: []string{"Name"},
		},
		{
			Section:    "Languages",
			Properties: []string{"Primary"},
		},
	}

	for _, requirement := range required {

		section := document.GetSection(requirement.Section)

		if section == nil {

			result.AddError(
				0,
				requirement.Section,
				"required section is missing",
			)

			continue
		}

		for _, key := range requirement.Properties {

			value, exists := section.Get(key)

			if !exists {

				result.AddError(
					section.Line,
					section.Name,
					fmt.Sprintf(
						"required property '%s' is missing",
						key,
					),
				)

			} else if strings.TrimSpace(value) == "" {

				result.AddError(
					section.Line,
					section.Name,
					fmt.Sprintf(
						"required property '%s' cannot be empty",
						key,
					),
				)
			}
		}
	}
}

func (result *ValidationResult) AddError(
	line int,
	section string,
	message string,
) {

	result.Errors = append(
		result.Errors,
		ValidationError{
			Line:    line,
			Section: section,
			Message: message,
		},
	)
}

func (result *ValidationResult) AddWarning(
	line int,
	section string,
	message string,
) {

	result.Warnings = append(
		result.Warnings,
		ValidationError{
			Line:    line,
			Section: section,
			Message: message,
		},
	)
}

func (result ValidationResult) Valid() bool {
	return len(result.Errors) == 0
}

func (result ValidationResult) Print() {

	for _, warning := range result.Warnings {
		printDiagnostic("WARNING", warning)
	}

	for _, err := range result.Errors {
		printDiagnostic("ERROR", err)
	}

	fmt.Printf(
		"\n[NKK] %d error(s), %d warning(s)\n",
		len(result.Errors),
		len(result.Warnings),
	)

	if result.Valid() {
		fmt.Println("[NKK] Document is valid.")
	} else {
		fmt.Println("[NKK] Document validation failed.")
	}
}

func printDiagnostic(
	level string,
	diagnostic ValidationError,
) {

	location := ""

	if diagnostic.Line > 0 {
		location = fmt.Sprintf(
			"Line %d",
			diagnostic.Line,
		)
	}

	if diagnostic.Section != "" {

		if location != "" {
			location += " | "
		}

		location += "$" + diagnostic.Section
	}

	if location != "" {
		location = " [" + location + "]"
	}

	fmt.Printf(
		"[NKK %s]%s %s\n",
		level,
		location,
		diagnostic.Message,
	)
}

func ValidateFile(path string) error {

	document, err := ParseFile(path)

	if err != nil {
		return err
	}

	result := Validate(document)

	result.Print()

	if !result.Valid() {
		return fmt.Errorf("validation failed")
	}

	return nil
}
