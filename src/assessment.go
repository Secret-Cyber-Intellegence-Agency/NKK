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
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type AssessmentCheck struct {
	Name    string
	Status  string
	Message string
}

type AssessmentResult struct {
	Project string
	Root    string
	Checks  []AssessmentCheck
}

var languageExtensions = map[string]string{
	".c":     "C",
	".cpp":   "C++",
	".cc":    "C++",
	".cxx":   "C++",
	".hpp":   "C++",
	".go":    "Go",
	".rs":    "Rust",
	".java":  "Java",
	".kt":    "Kotlin",
	".kts":   "Kotlin",
	".js":    "JavaScript",
	".jsx":   "JavaScript",
	".mjs":   "JavaScript",
	".cjs":   "JavaScript",
	".ts":    "TypeScript",
	".tsx":   "TypeScript",
	".cs":    "C#",
	".py":    "Python",
	".lua":   "Lua",
	".luau":  "Luau",
	".sql":   "SQL",
	".asm":   "Assembly",
	".s":     "Assembly",
	".swift": "Swift",
	".rb":    "Ruby",
	".php":   "PHP",
	".zig":   "Zig",
	".dart":  "Dart",
	".html":  "HTML",
	".css":   "CSS",
	".sh":    "Shell",
	".ps1":   "PowerShell",
}

var ignoredDirectories = map[string]bool{
	".git":         true,
	".svn":         true,
	"node_modules": true,
	"vendor":       true,
	"target":       true,
	"build":        true,
	"dist":         true,
	"bin":          true,
	"obj":          true,
	".idea":        true,
	"__pycache__":  true,
}

func Assess(document *Document) (*AssessmentResult, error) {

	if document == nil {
		return nil, fmt.Errorf("document does not exist")
	}

	root, err := filepath.Abs(
		filepath.Dir(document.Path),
	)

	if err != nil {
		return nil, err
	}

	result := &AssessmentResult{
		Project: "Untitled",
		Root:    root,
	}

	if project := document.GetSection("Project"); project != nil {

		if name, exists := project.Get("Name"); exists {
			result.Project = name
		}
	}

	if err := assessLanguages(document, result); err != nil {
		return nil, err
	}

	assessRequiredFiles(document, result)
	assessManualRequirements(document, result)

	if err := Enforce(document, result); err != nil {
		return nil, err
	}

	return result, nil
}

func assessLanguages(
	document *Document,
	result *AssessmentResult,
) error {

	section := document.GetSection("Languages")

	if section == nil {
		result.Add(
			"Languages",
			"FAIL",
			"language declaration is missing",
		)

		return nil
	}

	allowed := make(map[string]bool)

	for _, key := range []string{
		"Primary",
		"Secondary",
		"Storage",
		"Allowed",
	} {

		value, exists := section.Get(key)

		if !exists {
			continue
		}

		for _, language := range splitValues(value) {
			allowed[normalizeLanguage(language)] = true
		}
	}

	detected, err := detectLanguages(result.Root)

	if err != nil {
		return err
	}

	if len(detected) == 0 {

		result.Add(
			"Languages",
			"REVIEW",
			"no recognized source files detected",
		)

		return nil
	}

	languages := make([]string, 0, len(detected))

	for language := range detected {
		languages = append(languages, language)
	}

	sort.Strings(languages)

	for _, language := range languages {

		message := fmt.Sprintf(
			"%d source file(s) detected",
			detected[language],
		)

		if allowed[normalizeLanguage(language)] {

			result.Add(
				language,
				"PASS",
				message,
			)

		} else {

			result.Add(
				language,
				"REVIEW",
				message+"; language is undeclared",
			)
		}
	}

	primary, exists := section.Get("Primary")

	if exists {

		for _, language := range splitValues(primary) {

			found := false

			for detectedLanguage := range detected {

				if normalizeLanguage(detectedLanguage) ==
					normalizeLanguage(language) {

					found = true
					break
				}
			}

			if !found {

				result.Add(
					"Primary Language",
					"REVIEW",
					language+" was declared but not detected",
				)
			}
		}
	}

	return nil
}

func detectLanguages(root string) (map[string]int, error) {

	detected := make(map[string]int)

	err := filepath.WalkDir(
		root,
		func(path string, entry fs.DirEntry, err error) error {

			if err != nil {
				return err
			}

			if entry.IsDir() {

				if path != root &&
					ignoredDirectories[entry.Name()] {

					return filepath.SkipDir
				}

				return nil
			}

			if entry.Type()&fs.ModeSymlink != 0 {
				return nil
			}

			if !entry.Type().IsRegular() {
				return nil
			}

			extension := strings.ToLower(
				filepath.Ext(entry.Name()),
			)

			if language, exists := languageExtensions[extension]; exists {
				detected[language]++
			}

			return nil
		},
	)

	return detected, err
}

func assessRequiredFiles(
	document *Document,
	result *AssessmentResult,
) {

	section := document.GetSection("Requirements")

	if section == nil {
		return
	}

	value, exists := section.Get("RequiredFiles")

	if !exists {
		return
	}

	for _, name := range splitValues(value) {

		clean := filepath.Clean(name)

		if filepath.IsAbs(clean) ||
			filepath.VolumeName(clean) != "" ||
			clean == ".." ||
			strings.HasPrefix(
				clean,
				".."+string(filepath.Separator),
			) {

			result.Add(
				name,
				"FAIL",
				"invalid project-relative path",
			)

			continue
		}

		// resolve symlinks first, otherwise link.txt -> /somewhere/else passed as "exists"
		// even tho its not in the project at all. $Enforce already did this, $Requirements didnt
		root, err := filepath.EvalSymlinks(result.Root)

		if err != nil {

			result.Add(name, "REVIEW", err.Error())
			continue
		}

		path, err := filepath.EvalSymlinks(
			filepath.Join(root, clean),
		)

		if err != nil {

			message := err.Error()

			if os.IsNotExist(err) {
				message = "required file is missing"
			}

			result.Add(
				name,
				"FAIL",
				message,
			)

			continue
		}

		if relative, err := filepath.Rel(root, path); err != nil ||
			!filepath.IsLocal(relative) {

			result.Add(
				name,
				"FAIL",
				"path resolves outside project",
			)

			continue
		}

		info, err := os.Stat(path)

		if err != nil {

			result.Add(name, "REVIEW", err.Error())
			continue
		}

		if !info.Mode().IsRegular() {

			result.Add(
				name,
				"FAIL",
				"expected a regular file",
			)

			continue
		}

		result.Add(
			name,
			"PASS",
			"required file exists",
		)
	}
}

func assessManualRequirements(
	document *Document,
	result *AssessmentResult,
) {

	names := []string{
		"Rules",
		"Requirements",
		"Objectives",
		"Assessment",
		"Security",
		"Testing",
		"Performance",
		"Restrictions",
		"Dependencies",
		"Release",
	}

	for _, name := range names {

		section := document.GetSection(name)

		if section == nil {
			continue
		}

		for _, entry := range section.Entries {

			result.Add(
				section.Name,
				"REVIEW",
				entry,
			)
		}

		for _, property := range section.Properties {

			// already checked for real up in assessRequiredFiles, dont double list it
			if strings.EqualFold(section.Name, "Requirements") &&
				strings.EqualFold(property.Key, "RequiredFiles") {

				continue
			}

			if strings.TrimSpace(property.Value) == "" {
				continue
			}

			result.Add(
				section.Name+"."+property.Key,
				"REVIEW",
				property.Value,
			)
		}
	}
}

func splitValues(value string) []string {

	var values []string

	for _, item := range strings.Split(value, ",") {

		item = strings.TrimSpace(item)

		if item == "" ||
			strings.EqualFold(item, "None") {

			continue
		}

		values = append(values, item)
	}

	return values
}

func normalizeLanguage(language string) string {

	language = strings.ToLower(
		strings.TrimSpace(language),
	)

	switch language {

	case "ts":
		return "typescript"

	case "js":
		return "javascript"

	case "cpp":
		return "c++"

	case "csharp":
		return "c#"

	case "golang":
		return "go"

	case "asm":
		return "assembly"

	default:
		return language
	}
}

func (result *AssessmentResult) Add(
	name string,
	status string,
	message string,
) {

	result.Checks = append(
		result.Checks,
		AssessmentCheck{
			Name:    name,
			Status:  status,
			Message: message,
		},
	)
}

func (result AssessmentResult) Passed() bool {

	for _, check := range result.Checks {

		if check.Status == "FAIL" {
			return false
		}
	}

	return true
}

func (result AssessmentResult) Print() {

	passed := 0
	failed := 0
	review := 0

	fmt.Println()
	fmt.Println("========================================")
	fmt.Println("          NKK PROJECT ASSESSMENT")
	fmt.Println("========================================")
	fmt.Printf("Project: %s\n", result.Project)
	fmt.Printf("Root:    %s\n", result.Root)
	fmt.Println()

	for _, check := range result.Checks {

		fmt.Printf(
			"[%-6s] %s: %s\n",
			check.Status,
			check.Name,
			check.Message,
		)

		switch check.Status {

		case "PASS":
			passed++

		case "FAIL":
			failed++

		case "REVIEW":
			review++
		}
	}

	fmt.Println()
	fmt.Println("----------------------------------------")
	fmt.Printf("Passed:        %d\n", passed)
	fmt.Printf("Failed:        %d\n", failed)
	fmt.Printf("Manual Review: %d\n", review)
	fmt.Printf("Total Checks:  %d\n", len(result.Checks))
	fmt.Println("----------------------------------------")

	if failed > 0 {
		fmt.Println("[NKK] Assessment failed.")
	} else if review > 0 {
		fmt.Println("[NKK] Manual review required.")
	} else if passed == 0 {
		fmt.Println("[NKK] No automated checks performed.")
	} else {
		fmt.Println("[NKK] Assessment passed.")
	}

	fmt.Println()
}

func AssessFile(path string) error {

	document, err := ParseFile(path)

	if err != nil {
		return err
	}

	validation := Validate(document)

	if !validation.Valid() {

		validation.Print()

		return fmt.Errorf(
			"assessment requires a valid document",
		)
	}

	result, err := Assess(document)

	if err != nil {
		return err
	}

	result.Print()

	if !result.Passed() {
		return fmt.Errorf("project assessment failed")
	}

	return nil
}
