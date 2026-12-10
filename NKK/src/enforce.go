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

type EnforceFileInfo struct {
	Path     string
	Language string
}

type CommentSpan struct {
	Start int
	End   int
}

type CommentLayout struct {
	Header bool
	Footer bool
	Inline int
}

func Enforce(
	document *Document,
	result *AssessmentResult,
) error {

	section := document.GetSection("Enforce")

	if section == nil {
		return nil
	}

	if len(section.Properties) == 0 {

		result.Add(
			"Enforce",
			"REVIEW",
			"no enforceable requirements declared",
		)

		return nil
	}

	for _, entry := range section.Entries {

		result.Add(
			"Enforce",
			"REVIEW",
			"unstructured requirement: "+entry,
		)
	}

	files, err := collectEnforceFiles(result.Root)

	if err != nil {
		return err
	}

	for _, property := range section.Properties {

		name := strings.ToLower(property.Key)

		switch name {

		case "languages":

			enforceLanguages(
				files,
				property.Value,
				result,
			)

		case "requiredfiles":

			enforceRequiredFiles(
				property.Value,
				result,
			)

		case "headers", "footers", "inlinecomments":

			enforceComments(
				files,
				name,
				property.Value,
				result,
			)

		default:

			result.Add(
				"Enforce."+property.Key,
				"FAIL",
				"unknown enforcement property",
			)
		}
	}

	return nil
}

func collectEnforceFiles(
	root string,
) ([]EnforceFileInfo, error) {

	var files []EnforceFileInfo

	err := filepath.WalkDir(
		root,
		func(
			path string,
			entry fs.DirEntry,
			err error,
		) error {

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

			if !entry.Type().IsRegular() {
				return nil
			}

			extension := strings.ToLower(
				filepath.Ext(entry.Name()),
			)

			language, exists := languageExtensions[extension]

			if extension == ".h" {
				language = "C/C++"
				exists = true
			}

			if exists {

				files = append(
					files,
					EnforceFileInfo{
						Path:     path,
						Language: language,
					},
				)
			}

			return nil
		},
	)

	return files, err
}

func enforceLanguages(
	files []EnforceFileInfo,
	value string,
	result *AssessmentResult,
) {

	allowed := make(map[string]bool)

	for _, language := range splitValues(value) {

		allowed[normalizeLanguage(language)] = true
	}

	if len(allowed) == 0 {

		result.Add(
			"Enforce.Languages",
			"FAIL",
			"no permitted languages declared",
		)

		return
	}

	if len(files) == 0 {

		result.Add(
			"Enforce.Languages",
			"REVIEW",
			"no recognized source files found",
		)

		return
	}

	detected := make(map[string]int)

	for _, file := range files {
		detected[file.Language]++
	}

	names := make([]string, 0, len(detected))

	for language := range detected {
		names = append(names, language)
	}

	sort.Strings(names)

	for _, language := range names {

		permitted := allowed[normalizeLanguage(language)]

		if language == "C/C++" {
			permitted = allowed["c"] || allowed["c++"]
		}

		status := "FAIL"
		message := "language is prohibited"

		if permitted {
			status = "PASS"
			message = "language is permitted"
		}

		result.Add(
			"Enforce.Languages."+language,
			status,
			fmt.Sprintf(
				"%s; %d file(s)",
				message,
				detected[language],
			),
		)
	}
}

func enforceRequiredFiles(
	value string,
	result *AssessmentResult,
) {

	names := splitValues(value)

	if len(names) == 0 {

		result.Add(
			"Enforce.RequiredFiles",
			"FAIL",
			"no required files declared",
		)

		return
	}

	root, err := filepath.EvalSymlinks(result.Root)

	if err != nil {

		result.Add(
			"Enforce.RequiredFiles",
			"REVIEW",
			err.Error(),
		)

		return
	}

	for _, name := range names {

		label := "Enforce.RequiredFiles." + name

		if !filepath.IsLocal(name) {

			result.Add(
				label,
				"FAIL",
				"invalid project-relative path",
			)

			continue
		}

		target, err := filepath.EvalSymlinks(
			filepath.Join(root, name),
		)

		if err != nil {

			status := "REVIEW"

			if os.IsNotExist(err) {
				status = "FAIL"
			}

			result.Add(label, status, err.Error())
			continue
		}

		relative, err := filepath.Rel(root, target)

		if err != nil || !filepath.IsLocal(relative) {

			result.Add(
				label,
				"FAIL",
				"path resolves outside project",
			)

			continue
		}

		info, err := os.Stat(target)

		if err != nil {

			result.Add(label, "REVIEW", err.Error())
			continue
		}

		if !info.Mode().IsRegular() {

			result.Add(
				label,
				"FAIL",
				"expected a regular file",
			)

			continue
		}

		result.Add(
			label,
			"PASS",
			"required file exists",
		)
	}
}

func enforceComments(
	files []EnforceFileInfo,
	rule string,
	value string,
	result *AssessmentResult,
) {

	value = strings.ToLower(
		strings.TrimSpace(value),
	)

	valid := false

	switch rule {

	case "headers", "footers":
		valid = value == "required" ||
			value == "prohibited" ||
			value == "optional"

	case "inlinecomments":
		valid = value == "prohibited" ||
			value == "allowed"
	}

	if !valid {

		result.Add(
			"Enforce."+rule,
			"FAIL",
			"invalid enforcement value: "+value,
		)

		return
	}

	if value == "optional" || value == "allowed" {

		result.Add(
			"Enforce."+rule,
			"PASS",
			"no restriction requested",
		)

		return
	}

	if len(files) == 0 {

		result.Add(
			"Enforce."+rule,
			"REVIEW",
			"no recognized source files found",
		)

		return
	}

	for _, file := range files {

		name, err := filepath.Rel(
			result.Root,
			file.Path,
		)

		if err != nil {
			name = file.Path
		}

		label := "Enforce." + rule + "." + name

		data, err := os.ReadFile(file.Path)

		if err != nil {

			result.Add(label, "REVIEW", err.Error())
			continue
		}

		layout, err := inspectCommentLayout(
			string(data),
			file.Language,
		)

		if err != nil {

			result.Add(label, "REVIEW", err.Error())
			continue
		}

		passed := false
		message := ""

		switch rule {

		case "headers":

			passed = layout.Header == (value == "required")
			message = fmt.Sprintf(
				"header present: %t",
				layout.Header,
			)

		case "footers":

			passed = layout.Footer == (value == "required")
			message = fmt.Sprintf(
				"footer present: %t",
				layout.Footer,
			)

		case "inlinecomments":

			passed = layout.Inline == 0
			message = fmt.Sprintf(
				"%d body comment(s) detected",
				layout.Inline,
			)
		}

		status := "FAIL"

		if passed {
			status = "PASS"
		}

		result.Add(label, status, message)
	}
}

func inspectCommentLayout(
	source string,
	language string,
) (CommentLayout, error) {

	layout := CommentLayout{}

	source = strings.TrimPrefix(source, "\uFEFF")
	source = strings.ReplaceAll(source, "\r\n", "\n")

	if strings.Contains(source, "\r") {

		return layout, fmt.Errorf(
			"unsupported line-ending format",
		)
	}

	switch language {

	case "Java", "Go", "C", "C++", "C/C++":

	default:

		return layout, fmt.Errorf(
			"comment inspection unsupported for %s",
			language,
		)
	}

	if language == "Java" &&
		(strings.Contains(source, `\u`) ||
			strings.Contains(source, `"""`)) {

		return layout, fmt.Errorf(
			"Java Unicode escapes or text blocks require review",
		)
	}

	if language == "C" ||
		language == "C++" ||
		language == "C/C++" {

		if strings.Contains(source, "\\\n") ||
			strings.Contains(source, `R"`) ||
			strings.Contains(source, "??/") {

			return layout, fmt.Errorf(
				"complex C/C++ syntax requires review",
			)
		}
	}

	spans, err := scanCommentSpans(source, language)

	if err != nil {
		return layout, err
	}

	left := 0
	right := len(source)

	headerCount := 0
	footerCount := 0

	for _, span := range spans {

		if strings.TrimSpace(
			source[left:span.Start],
		) != "" || !standaloneComment(source, span) {

			break
		}

		left = span.End
		headerCount++
	}

	for index := len(spans) - 1; index >= headerCount; index-- {

		span := spans[index]

		if strings.TrimSpace(
			source[span.End:right],
		) != "" || !standaloneComment(source, span) {

			break
		}

		right = span.Start
		footerCount++
	}

	if strings.TrimSpace(source[left:right]) == "" {

		return layout, fmt.Errorf(
			"file contains no identifiable source body",
		)
	}

	layout.Header = headerCount > 0
	layout.Footer = footerCount > 0

	layout.Inline = len(spans) -
		headerCount -
		footerCount

	return layout, nil
}

func standaloneComment(
	source string,
	span CommentSpan,
) bool {

	start := strings.LastIndex(
		source[:span.Start],
		"\n",
	) + 1

	end := strings.Index(
		source[span.End:],
		"\n",
	)

	if end == -1 {
		end = len(source)
	} else {
		end += span.End
	}

	return strings.TrimSpace(
		source[start:span.Start],
	) == "" && strings.TrimSpace(
		source[span.End:end],
	) == ""
}

func scanCommentSpans(
	source string,
	language string,
) ([]CommentSpan, error) {

	var spans []CommentSpan

	for index := 0; index < len(source); {

		if strings.HasPrefix(source[index:], "//") {

			start := index

			end := strings.Index(
				source[index:],
				"\n",
			)

			if end == -1 {
				index = len(source)
			} else {
				index += end
			}

			spans = append(
				spans,
				CommentSpan{
					Start: start,
					End:   index,
				},
			)

			continue
		}

		if strings.HasPrefix(source[index:], "/*") {

			start := index

			end := strings.Index(
				source[index+2:],
				"*/",
			)

			if end == -1 {
				return nil, fmt.Errorf(
					"unterminated block comment",
				)
			}

			index += end + 4

			spans = append(
				spans,
				CommentSpan{
					Start: start,
					End:   index,
				},
			)

			continue
		}

		character := source[index]

		if character == '`' && language == "Go" {

			end := strings.Index(
				source[index+1:],
				"`",
			)

			if end == -1 {

				return nil, fmt.Errorf(
					"unterminated raw string",
				)
			}

			index += end + 2
			continue
		}

		if character == '"' || character == '\'' {

			quote := character
			index++

			closed := false

			for index < len(source) {

				if source[index] == '\\' {

					index += 2
					continue
				}

				if source[index] == '\n' {
					break
				}

				if source[index] == quote {

					index++
					closed = true
					break
				}

				index++
			}

			if !closed {

				return nil, fmt.Errorf(
					"unrecognized or unterminated literal",
				)
			}

			continue
		}

		index++
	}

	return spans, nil
}

func EnforceDocumentFile(path string) error {

	document, err := ParseFile(path)

	if err != nil {
		return err
	}

	validation := Validate(document)

	if !validation.Valid() {

		validation.Print()

		return fmt.Errorf(
			"enforcement requires a valid document",
		)
	}

	if document.GetSection("Enforce") == nil {

		return fmt.Errorf(
			"no $Enforce section declared",
		)
	}

	root, err := filepath.Abs(
		filepath.Dir(path),
	)

	if err != nil {
		return err
	}

	result := &AssessmentResult{
		Project: "Enforcement",
		Root:    root,
	}

	if project := document.GetSection("Project"); project != nil {

		if name, exists := project.Get("Name"); exists {
			result.Project = name
		}
	}

	if err := Enforce(document, result); err != nil {
		return err
	}

	result.Print()

	for _, check := range result.Checks {

		if check.Status != "PASS" {

			return fmt.Errorf(
				"enforcement did not fully pass",
			)
		}
	}

	return nil
}
