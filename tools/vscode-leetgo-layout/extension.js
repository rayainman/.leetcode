// When a leetgo solution (go/<problem>/solution.go) becomes active, show the
// problem's question.md preview in the current group and move the solution
// one group to the right, so the description sits on the left.
const vscode = require("vscode");
const path = require("path");
const fs = require("fs");

const arranged = new Set();

async function arrange(editor) {
  if (!editor) return;
  const file = editor.document.uri.fsPath;
  if (path.basename(file) !== "solution.go") return;
  const dir = path.dirname(file);
  if (path.basename(path.dirname(dir)) !== "go") return;
  const question = path.join(dir, "question.md");
  if (arranged.has(file) || !fs.existsSync(question)) return;
  arranged.add(file);

  const column = editor.viewColumn;
  await vscode.commands.executeCommand("markdown.showPreview", vscode.Uri.file(question));
  await vscode.window.showTextDocument(editor.document, { viewColumn: column, preview: false });
  await vscode.commands.executeCommand("workbench.action.moveEditorToRightGroup");
}

function activate(context) {
  context.subscriptions.push(vscode.window.onDidChangeActiveTextEditor(arrange));
  arrange(vscode.window.activeTextEditor);
}

module.exports = { activate };
