//oooo   oooo oooo   oooo oooo   oooo 
// 8888o  88   888  o88    888  o88   
// 88 888o88   888888      888888     
// 88   8888   888  88o    888  88o   
//o88o    88  o888o o888o o888o o888o 
//                                    
// Author(s): Besttimegirl
// License: XLK V99.9 (c)
// Sector: Charlie

const vscode = require("vscode");
const path = require("path");
const { execFile } = require("child_process");

function activate(context) {

    const output = vscode.window.createOutputChannel("NKK");
    const diagnostics = vscode.languages.createDiagnosticCollection("nkk");

    const executable = context.asAbsolutePath(
        path.join(
            "bin",
            process.platform === "win32" ? "nkk.exe" : "nkk"
        )
    );

    function execute(args) {

        return new Promise((resolve, reject) => {

            if (!vscode.workspace.isTrusted) {
                reject(new Error("NKK requires a trusted workspace."));
                return;
            }

            execFile(
                executable,
                args,
                {
                    encoding: "utf8",
                    windowsHide: true,
                    timeout: 30000,
                    maxBuffer: 8 * 1024 * 1024
                },
                (error, stdout, stderr) => {

                    if (error && typeof error.code !== "number") {
                        reject(error);
                        return;
                    }

                    resolve({
                        success: !error,
                        stdout,
                        stderr
                    });
                }
            );
        });
    }

    async function getDocument() {

        const editor = vscode.window.activeTextEditor;

        if (!editor || !["nkk", "nkt"].includes(editor.document.languageId)) {
           throw new Error("Open an NKK or NKT document first.");
        }

        const document = editor.document;

        if (document.uri.scheme !== "file") {
            throw new Error("Save the document to a local file first.");
        }

        if (path.extname(document.fileName).toLowerCase() !== ".nkk") {
            throw new Error(
                "NKT backend support is pending. Editor support is available."
            );
        }

        if (document.isDirty && !(await document.save())) {
            throw new Error("Unable to save the document.");
        }

        return document;
    }

    function display(result) {

        output.clear();

        if (result.stdout) {
            output.append(result.stdout);
        }

        if (result.stderr) {
            output.append(result.stderr);
        }

        output.show(true);
    }

    function register(name, callback) {

        context.subscriptions.push(
            vscode.commands.registerCommand(name, async () => {

                try {
                    await callback();
                } catch (error) {

                    vscode.window.showErrorMessage(
                        `NKK: ${error.message}`
                    );
                }
            })
        );
    }

    register("nkk.init", async () => {

        const folder = vscode.workspace.workspaceFolders?.[0];

        const destination = await vscode.window.showSaveDialog({
            defaultUri: folder
                ? vscode.Uri.joinPath(folder.uri, "Project.nkk")
                : undefined,
            filters: {
                "NKK Document": ["nkk"]
            }
        });

        if (!destination) {
            return;
        }

        const result = await execute([
            "init",
            destination.fsPath
        ]);

        if (!result.success) {
            display(result);
            throw new Error("Project initialization failed.");
        }

        const document = await vscode.workspace.openTextDocument(
            destination
        );

        await vscode.window.showTextDocument(document);

        vscode.window.showInformationMessage(
            "NKK project initialized."
        );
    });

    register("nkk.validate", async () => {

        const document = await getDocument();

        const result = await execute([
            "validate",
            document.fileName
        ]);

        diagnostics.delete(document.uri);

        const messages = [];

        const lines = (
            result.stdout + "\n" + result.stderr
        ).split(/\r?\n/);

        for (const line of lines) {

            const match = line.match(/\bline\s+(\d+)/i);

            const warning = line.includes("[NKK WARNING]");
            const error = line.includes("[NKK ERROR]");

            if (!warning && !error) {
                continue;
            }

            if (!match && line.includes("validation failed")) {
                continue;
            }

            const index = match
                ? Math.max(
                    0,
                    Math.min(
                        Number(match[1]) - 1,
                        document.lineCount - 1
                    )
                )
                : 0;

            const range = document.lineAt(index).range;

            const diagnostic = new vscode.Diagnostic(
                range,
                line.trim(),
                warning
                    ? vscode.DiagnosticSeverity.Warning
                    : vscode.DiagnosticSeverity.Error
            );

            diagnostic.source = "NKK";

            messages.push(diagnostic);
        }

        diagnostics.set(document.uri, messages);

        display(result);

        if (result.success) {

            vscode.window.showInformationMessage(
                "NKK document is valid."
            );

        } else {

            vscode.window.showErrorMessage(
                "NKK document validation failed."
            );
        }
    });

    register("nkk.assess", async () => {

        const document = await getDocument();

        const result = await execute([
            "assess",
            document.fileName
        ]);

        display(result);

        if (!result.success) {
            vscode.window.showErrorMessage(
                "NKK assessment failed."
            );
        }
    });

    register("nkk.format", async () => {

        const document = await getDocument();
        const editor = vscode.window.activeTextEditor;
        const version = document.version;

        const result = await execute([
            "format",
            document.fileName
        ]);

        if (!result.success) {
            display(result);
            throw new Error("Document formatting failed.");
        }

        if (
            !editor ||
            editor.document !== document ||
            document.version !== version
        ) {
            throw new Error("Document changed during formatting.");
        }

        const range = new vscode.Range(
            document.positionAt(0),
            document.positionAt(document.getText().length)
        );

        const applied = await editor.edit(builder => {

            builder.replace(range, result.stdout);
        });

        if (!applied) {
            throw new Error("Unable to apply formatting.");
        }

        diagnostics.delete(document.uri);

        vscode.window.showInformationMessage(
            "NKK document formatted."
        );
    });

    register("nkk.export", async () => {

        const document = await getDocument();

        const formats = [
            {
                label: "Markdown",
                extension: "md"
            },
            {
                label: "JSON",
                extension: "json"
            },
            {
                label: "Plain Text",
                extension: "txt"
            }
        ];

        const format = await vscode.window.showQuickPick(
            formats,
            {
                placeHolder: "Select an export format."
            }
        );

        if (!format) {
            return;
        }

        const destination = await vscode.window.showSaveDialog({
            defaultUri: vscode.Uri.file(
                document.fileName.replace(
                    /\.nkk$/i,
                    "." + format.extension
                )
            ),
            filters: {
                [format.label]: [format.extension]
            }
        });

        if (!destination) {
            return;
        }

        const result = await execute([
            "export",
            document.fileName,
            format.extension,
            destination.fsPath
        ]);

        display(result);

        if (!result.success) {
            throw new Error("Document export failed.");
        }

        vscode.window.showInformationMessage(
            "NKK document exported."
        );
    });

    register("nkk.version", async () => {

        const result = await execute(["version"]);

        display(result);

        if (!result.success) {
            throw new Error("Unable to retrieve NKK version.");
        }
    });

    context.subscriptions.push(
        output,
        diagnostics,
        vscode.workspace.onDidChangeTextDocument(event => {

            diagnostics.delete(event.document.uri);
        }),
        vscode.workspace.onDidCloseTextDocument(document => {

            diagnostics.delete(document.uri);
        })
    );
}

function deactivate() {}

module.exports = {
    activate,
    deactivate
};