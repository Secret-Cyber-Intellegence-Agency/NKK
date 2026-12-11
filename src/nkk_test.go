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
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleNKK = `<NKK>

$Project:{

    Name: Example
    Developer: XLK
    Version: 1.0

}

$Languages:{

    Primary: Go

}

$Rules:{

    / Keep it light.
    / No deps.

}

</NKK>
`

const sampleNKT = `<NKT>

$Name: Example
$Developer: XLK
$Language: Go, Java

$Rules:

    / Keep it light.

</NKT>
`

// drops a file in a temp dir n hands back the path
func writeTemp(t *testing.T, dir string, name string, content string) string {

	t.Helper()

	path := filepath.Join(dir, name)

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestParseNKK(t *testing.T) {

	document, err := Parse(strings.NewReader(sampleNKK))

	if err != nil {
		t.Fatal(err)
	}

	if len(document.Sections) != 3 {
		t.Fatalf("expected 3 sections, got %d", len(document.Sections))
	}

	name, _ := document.GetSection("Project").Get("Name")

	if name != "Example" {
		t.Fatalf("expected Example, got %q", name)
	}

	rules := document.GetSection("Rules")

	if len(rules.Entries) != 2 || rules.Entries[1] != "No deps." {
		t.Fatalf("entries came out wrong: %v", rules.Entries)
	}
}

func TestParseErrors(t *testing.T) {

	broken := map[string]string{
		"no opener":        "$Project:{\n}\n",
		"no closer":        "<NKK>\n$Project:{\nName: x\n}\n",
		"unclosed section": "<NKK>\n$Project:{\nName: x\n</NKK>\n",
		"junk after end":   "<NKK>\n</NKK>\nhello\n",
		"bad section name": "<NKK>\n$9lives:{\n}\n</NKK>\n",
		"not a property":   "<NKK>\n$Project:{\njust words\n}\n</NKK>\n",
		"empty key":        "<NKK>\n$Project:{\n: value\n}\n</NKK>\n",
		"empty file":       "",
	}

	for label, content := range broken {

		if _, err := Parse(strings.NewReader(content)); err == nil {
			t.Errorf("%s: expected a parse error", label)
		}
	}
}

func TestParseBOM(t *testing.T) {

	// windows editors love sneaking a BOM in front, it has to still parse
	if _, err := Parse(strings.NewReader("\xef\xbb\xbf" + sampleNKK)); err != nil {
		t.Fatal(err)
	}
}

func TestParseNKT(t *testing.T) {

	document, err := ParseNKT(strings.NewReader(sampleNKT))

	if err != nil {
		t.Fatal(err)
	}

	primary, exists := document.GetSection("Languages").Get("Primary")

	if !exists || primary != "Go, Java" {
		t.Fatalf("$Language should map to Languages.Primary, got %q", primary)
	}

	if !Validate(document).Valid() {
		t.Fatal("compact sample should validate")
	}

	if _, err := ParseNKT(strings.NewReader("<NKT>\n$Rules: {\n</NKT>\n")); err == nil {
		t.Fatal("NKT braces should be rejected")
	}
}

func TestValidate(t *testing.T) {

	document, _ := Parse(strings.NewReader(sampleNKK))

	if result := Validate(document); !result.Valid() {
		t.Fatalf("sample should be valid: %v", result.Errors)
	}

	duplicate := "<NKK>\n$Project:{\nName: a\nname: b\n}\n$Languages:{\nPrimary: Go\n}\n$project:{\nName: c\n}\n</NKK>\n"

	document, err := Parse(strings.NewReader(duplicate))

	if err != nil {
		t.Fatal(err)
	}

	result := Validate(document)

	if len(result.Errors) != 2 {
		t.Fatalf("expected 2 duplicate errors, got %v", result.Errors)
	}

	missing := "<NKK>\n$Project:{\nName:\n}\n</NKK>\n"

	document, _ = Parse(strings.NewReader(missing))

	if Validate(document).Valid() {
		t.Fatal("empty Name n no $Languages should fail")
	}
}

func TestSectionCaseInsensitive(t *testing.T) {

	// this one used to fail w "required section is missing" even tho its right there
	content := "<NKK>\n$project:{\nname: Example\n}\n$languages:{\nprimary: Go\n}\n</NKK>\n"

	document, err := Parse(strings.NewReader(content))

	if err != nil {
		t.Fatal(err)
	}

	if result := Validate(document); !result.Valid() {
		t.Fatalf("lowercase names should validate: %v", result.Errors)
	}
}

func TestCheckExtension(t *testing.T) {

	for _, good := range []string{"a.nkk", "a.NKK", "a.nkt", "dir/b.Nkt"} {

		if err := checkExtension(good); err != nil {
			t.Errorf("%s should be accepted", good)
		}
	}

	for _, bad := range []string{"a.txt", "a", "a.nkk.bak"} {

		if err := checkExtension(bad); err == nil {
			t.Errorf("%s should be rejected", bad)
		}
	}
}

func TestFormatRoundTrip(t *testing.T) {

	// format then parse again, if anything changes the formatter is lying
	original, _ := Parse(strings.NewReader(sampleNKK))

	again, err := Parse(strings.NewReader(FormatDocument(original)))

	if err != nil {
		t.Fatal(err)
	}

	if FormatDocument(original) != FormatDocument(again) {
		t.Fatal("NKK format is not stable")
	}

	compact, _ := ParseNKT(strings.NewReader(sampleNKT))

	compactAgain, err := ParseNKT(strings.NewReader(FormatNKT(compact)))

	if err != nil {
		t.Fatal(err)
	}

	if FormatNKT(compact) != FormatNKT(compactAgain) {
		t.Fatal("NKT format is not stable")
	}
}

func TestExportFormats(t *testing.T) {

	document, _ := Parse(strings.NewReader(sampleNKK))

	for _, format := range []string{"md", "markdown", "json", "txt", "text", "nkk", "nkt"} {

		output, err := Export(document, format)

		if err != nil || output == "" {
			t.Errorf("%s export failed: %v", format, err)
		}
	}

	if _, err := Export(document, "pdf"); err == nil {
		t.Error("pdf isnt a format, should error")
	}

	output, _ := Export(document, "json")

	var decoded ExportDocument

	if err := json.Unmarshal([]byte(output), &decoded); err != nil {
		t.Fatalf("json export isnt valid json: %v", err)
	}

	if decoded.Sections[0].Properties["Name"] != "Example" {
		t.Fatal("json export lost the project name")
	}
}

func TestCommentLayout(t *testing.T) {

	source := "// header\n\npackage main\n\n// inline one\nfunc main() {\n\ts := \"// not a comment\"\n\t_ = s\n}\n\n// footer\n"

	layout, err := inspectCommentLayout(source, "Go")

	if err != nil {
		t.Fatal(err)
	}

	if !layout.Header || !layout.Footer || layout.Inline != 1 {
		t.Fatalf("got %+v, wanted header, footer n 1 inline", layout)
	}

	if _, err := inspectCommentLayout(source, "Python"); err == nil {
		t.Fatal("python isnt supported yet, should error")
	}
}

func TestRunCommands(t *testing.T) {

	dir := t.TempDir()

	standard := writeTemp(t, dir, "project.nkk", sampleNKK)
	compact := writeTemp(t, dir, "program.nkt", sampleNKT)

	writeTemp(t, dir, "main.go", "package main\n")

	cases := []struct {
		args []string
		code int
	}{
		{[]string{"help"}, 0},
		{[]string{"version"}, 0},
		{[]string{"validate", standard}, 0},
		{[]string{"validate", compact}, 0},
		{[]string{"read", compact}, 0},
		{[]string{"format", standard}, 0},
		{[]string{"format", compact}, 0},
		{[]string{"export", standard, "json"}, 0},
		{[]string{"export", compact, "md"}, 0},
		{[]string{"export", standard}, 1},
		{[]string{"export", standard, "pdf"}, 1},
		{[]string{"enforce", standard}, 1},
		{[]string{"validate", filepath.Join(dir, "nope.txt")}, 1},
		{[]string{"bogus"}, 1},
	}

	for _, c := range cases {

		if code := run(c.args); code != c.code {
			t.Errorf("nkk %v: exit %d, wanted %d", c.args, code, c.code)
		}
	}

	destination := filepath.Join(dir, "out.md")

	if code := run([]string{"export", standard, "md", destination}); code != 0 {
		t.Fatal("export to a file failed")
	}

	// second time has to refuse, export never overwrites
	if code := run([]string{"export", standard, "md", destination}); code != 1 {
		t.Fatal("export overwrote an existing file")
	}
}

func TestInitTemplates(t *testing.T) {

	dir := t.TempDir()

	for _, name := range []string{"new.nkk", "new.nkt"} {

		path := filepath.Join(dir, name)

		if code := run([]string{"init", path}); code != 0 {
			t.Fatalf("init %s failed", name)
		}

		// fresh template has to at least parse, empty fields r fine
		if _, err := ParseFile(path); err != nil {
			t.Fatalf("%s template doesnt parse: %v", name, err)
		}

		if code := run([]string{"init", path}); code != 1 {
			t.Fatalf("init overwrote %s", name)
		}
	}
}

func TestEnforce(t *testing.T) {

	dir := t.TempDir()

	path := writeTemp(t, dir, "project.nkk", `<NKK>

$Project:{
    Name: Enforced
}

$Languages:{
    Primary: Go
}

$Enforce:{
    Languages: Go
    RequiredFiles: README.md
    Headers: required
    InlineComments: prohibited
}

</NKK>
`)

	writeTemp(t, dir, "README.md", "# hi\n")
	writeTemp(t, dir, "src/main.go", "// header\n\npackage main\n\nfunc main() {}\n")

	if code := run([]string{"enforce", path}); code != 0 {
		t.Fatal("clean project should pass enforce")
	}

	// now break it, java isnt allowed n the go file loses its header
	writeTemp(t, dir, "src/Other.java", "class Other {}\n")
	writeTemp(t, dir, "src/main.go", "package main\n\n// inline\nfunc main() {}\n")

	document, _ := ParseFile(path)

	result := &AssessmentResult{Root: dir}

	if err := Enforce(document, result); err != nil {
		t.Fatal(err)
	}

	failed := map[string]bool{}

	for _, check := range result.Checks {

		if check.Status == "FAIL" {
			failed[check.Name] = true
		}
	}

	for _, want := range []string{
		"Enforce.Languages.Java",
		"Enforce.headers." + filepath.Join("src", "main.go"),
		"Enforce.inlinecomments." + filepath.Join("src", "main.go"),
	} {

		if !failed[want] {
			t.Errorf("expected %s to fail, failures were %v", want, failed)
		}
	}
}
