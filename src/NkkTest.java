import java.nio.file.*;

public final class NkkTest {
    static int tests;
    static void check(boolean ok) {
        if (!ok) throw new AssertionError("Test failed: " + (tests + 1));
        tests++;
    }
    static void rejects(String text) {
        try { Nkk.validate(Nkk.parse(text)); }
        catch (IllegalArgumentException expected) { tests++; return; }
        throw new AssertionError("Accepted invalid document: " + text);
    }
    public static void main(String[] args) throws Exception {
        var doc = Nkk.parse(Nkk.TEMPLATE);
        Nkk.validate(doc);
        check(doc.sections().get("Languages").fields().get("Primary").equals("Java"));
        check(Nkk.parse(Nkk.render(doc)).equals(doc));
        check(Nkk.markdown(doc).contains("## Rules"));
        check(Nkk.parse("\uFEFF" + Nkk.TEMPLATE.replace("\n", "\r\n")).equals(doc));
        rejects(Nkk.TEMPLATE.replace("</NKK>", ""));
        rejects(Nkk.TEMPLATE.replace("Primary: Java", "Primary: Java\nPrimary: Rust"));
        rejects(Nkk.TEMPLATE.replace("Primary: Java", ""));
        rejects(Nkk.TEMPLATE.replace("/ All releases must pass testing.", "invalid"));
        rejects(Nkk.TEMPLATE + "extra");
        rejects(Nkk.TEMPLATE.replace("$Rules:{", "$Project:{"));
        Path root = Files.createTempDirectory("nkk-test-");
        try {
            check(!Nkk.assess(doc, root));
            Files.writeString(root.resolve("README.md"), "test");
            check(Nkk.assess(doc, root));
            try {
                Nkk.assess(Nkk.parse(Nkk.TEMPLATE.replace("RequiredFiles: README.md", "RequiredFiles: ../outside")), root);
                throw new AssertionError("Accepted outside path");
            } catch (IllegalArgumentException expected) { tests++; }
        } finally {
            Files.deleteIfExists(root.resolve("README.md"));
            Files.delete(root);
        }
        System.out.println(tests + " tests passed.");
    }
}
