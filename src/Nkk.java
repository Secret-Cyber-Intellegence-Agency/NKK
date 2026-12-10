import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.*;
import java.util.*;
import java.util.regex.*;

public final class Nkk {
    static final String VERSION = "0.1.0";
    static final Pattern SECTION = Pattern.compile("\\$([A-Za-z][A-Za-z0-9_.-]*)\\s*:\\s*\\{");
    static final Pattern FIELD = Pattern.compile("([A-Za-z][A-Za-z0-9_. -]*):\\s*(.*)");
    static final String TEMPLATE = """
        <NKK>

        $Project:{
            Name: MyProject
            Developer: YourName
            Version: 0.1.0
            Status: Development
            License: Undecided
        }

        $Languages:{
            Primary: Java
        }

        $Rules:{
            / Avoid unnecessary dependencies.
            / All releases must pass testing.
        }

        $Requirements:{
            RequiredFiles: README.md
        }

        $Objectives:{
            / Define the project objectives here.
        }

        $Assessment:{
            Security: Required
            Testing: Required
            Documentation: Required
        }

        </NKK>
        """;

    record Section(String name, Map<String, String> fields, List<String> items) {}
    record Document(Map<String, Section> sections) {}

    static IllegalArgumentException error(int line, String message) {
        return new IllegalArgumentException("Line " + line + ": " + message);
    }

    static Document parse(String text) {
        if (text.startsWith("\uFEFF")) text = text.substring(1);
        String[] lines = text.split("\\R", -1);
        Map<String, Section> sections = new LinkedHashMap<>();
        Section active = null;
        boolean opened = false, closed = false;
        for (int i = 0; i < lines.length; i++) {
            String line = lines[i].strip();
            int n = i + 1;
            if (line.isEmpty()) continue;
            if (!opened) {
                if (!line.equals("<NKK>")) throw error(n, "Expected <NKK>.");
                opened = true;
                continue;
            }
            if (closed) throw error(n, "Unexpected content after </NKK>.");
            if (active == null) {
                if (line.equals("</NKK>")) { closed = true; continue; }
                Matcher m = SECTION.matcher(line);
                if (!m.matches()) throw error(n, "Expected $Section:{ or </NKK>.");
                String name = m.group(1);
                if (sections.containsKey(name)) throw error(n, "Duplicate section: " + name);
                active = new Section(name, new LinkedHashMap<>(), new ArrayList<>());
                sections.put(name, active);
            } else {
                if (line.equals("}")) { active = null; continue; }
                if (line.startsWith("/")) {
                    String item = line.substring(1).strip();
                    if (item.isEmpty()) throw error(n, "Empty list item.");
                    active.items().add(item);
                    continue;
                }
                Matcher m = FIELD.matcher(line);
                if (!m.matches() || m.group(2).isBlank()) throw error(n, "Expected Key: Value, / item, or }.");
                String key = m.group(1).strip();
                if (active.fields().putIfAbsent(key, m.group(2).strip()) != null)
                    throw error(n, "Duplicate field: " + key);
            }
        }
        if (!opened || !closed || active != null) throw error(lines.length, "Incomplete NKK document.");
        return new Document(sections);
    }

    static void validate(Document doc) {
        Section project = doc.sections().get("Project");
        Section languages = doc.sections().get("Languages");
        if (project == null || !project.fields().containsKey("Name"))
            throw new IllegalArgumentException("$Project requires Name.");
        if (languages == null || !languages.fields().containsKey("Primary"))
            throw new IllegalArgumentException("$Languages requires Primary.");
    }

    static String read(Path path) throws IOException {
        return Files.readString(path, StandardCharsets.UTF_8);
    }

    static String render(Document doc) {
        StringBuilder out = new StringBuilder("<NKK>\n\n");
        for (Section s : doc.sections().values()) {
            out.append('$').append(s.name()).append(":{\n");
            s.fields().forEach((k,v) -> out.append("    ").append(k).append(": ").append(v).append('\n'));
            s.items().forEach(v -> out.append("    / ").append(v).append('\n'));
            out.append("}\n\n");
        }
        return out.append("</NKK>\n").toString();
    }

    static String markdown(Document doc) {
        StringBuilder out = new StringBuilder("# Project assessment specification\n\n");
        for (Section s : doc.sections().values()) {
            out.append("## ").append(s.name()).append("\n\n");
            s.fields().forEach((k,v) -> out.append("- ").append(k).append(": ").append(v).append('\n'));
            s.items().forEach(v -> out.append("- ").append(v).append('\n'));
            out.append('\n');
        }
        return out.toString();
    }

    static boolean assess(Document doc, Path root) throws IOException {
        root = root.toRealPath();
        if (!Files.isDirectory(root)) throw new IllegalArgumentException("Assessment root must be a directory.");
        Section req = doc.sections().get("Requirements");
        int pass = 0, fail = 0;
        if (req != null && req.fields().containsKey("RequiredFiles")) {
            for (String entry : req.fields().get("RequiredFiles").split(",", -1)) {
                String name = entry.strip();
                if (name.isEmpty()) throw new IllegalArgumentException("Empty RequiredFiles entry.");
                Path relative = Path.of(name);
                Path target = root.resolve(relative).normalize();
                if (relative.isAbsolute() || !target.startsWith(root))
                    throw new IllegalArgumentException("RequiredFiles must stay inside the project: " + name);
                boolean exists = Files.isRegularFile(target) && target.toRealPath().startsWith(root);
                System.out.println((exists ? "PASS " : "FAIL ") + name);
                if (exists) pass++; else fail++;
            }
        }
        System.out.printf("%d passed, %d failed.%n", pass, fail);
        if (pass + fail == 0) System.out.println("No automated checks declared.");
        System.out.println("Language declarations, free-text rules, security, testing and other requirements require manual review in this release.");
        return fail == 0;
    }

    static void usage() {
        System.out.println("NKK " + VERSION + " | XLK\n" +
            "nkk init [file]\n" +
            "nkk read <file>\n" +
            "nkk validate <file>\n" +
            "nkk assess <file> [project-directory]\n" +
            "nkk export <file> <output.md>\n" +
            "nkk version");
    }

    static void require(String[] args, int min, int max) {
        if (args.length < min || args.length > max) throw new IllegalArgumentException("Invalid arguments. Run with no arguments for usage.");
    }

    static int run(String[] args) throws IOException {
        if (args.length == 0 || args[0].equals("help") || args[0].equals("--help")) { usage(); return 0; }
        String command = args[0];
        switch (command) {
            case "version" -> { require(args, 1, 1); System.out.println(VERSION); }
            case "init" -> {
                require(args, 1, 2);
                Path path = Path.of(args.length == 2 ? args[1] : "project.nkk");
                Files.writeString(path, TEMPLATE, StandardCharsets.UTF_8, StandardOpenOption.CREATE_NEW);
                System.out.println("Created " + path);
            }
            case "read", "validate", "assess", "export" -> {
                int min = command.equals("export") ? 3 : 2;
                int max = command.equals("assess") || command.equals("export") ? 3 : 2;
                require(args, min, max);
                Path path = Path.of(args[1]);
                Document doc = parse(read(path));
                validate(doc);
                switch (command) {
                    case "read" -> System.out.print(render(doc));
                    case "validate" -> System.out.println("Valid NKK document: " + path);
                    case "assess" -> {
                        Path root = args.length == 3 ? Path.of(args[2]) : path.toAbsolutePath().getParent();
                        if (!assess(doc, root)) return 1;
                    }
                    case "export" -> {
                        Path output = Path.of(args[2]);
                        Files.writeString(output, markdown(doc), StandardCharsets.UTF_8, StandardOpenOption.CREATE_NEW);
                        System.out.println("Exported " + output);
                    }
                }
            }
            default -> throw new IllegalArgumentException("Unknown command: " + command);
        }
        return 0;
    }

    public static void main(String[] args) {
        try { System.exit(run(args)); }
        catch (IOException | IllegalArgumentException e) { System.err.println("NKK: " + e.getMessage()); System.exit(2); }
    }
}
