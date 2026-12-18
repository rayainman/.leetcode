#!/usr/bin/env bash
# Patch the VS Code LeetCode extension so the problem description, test
# results and solutions open in the left column and the code in the right.
# The extension hard-codes these columns; there is no setting for it.
# Rerun after the extension updates. Safe to run more than once.
set -euo pipefail

ext=$(ls -d "$USERPROFILE"/.vscode/extensions/leetcode.vscode-leetcode-* 2>/dev/null | sort -V | tail -1)
[ -n "$ext" ] || { echo "LeetCode extension not found" >&2; exit 1; }
src="$ext/out/src"

# Code Now: open the solution file in the right column.
sed -i '/showTextDocument(vscode.Uri.file(finalPath)/,/viewColumn/ s/ViewColumn\.One/ViewColumn.Two/' "$src/commands/show.js"

# Description and solution in side mode: left column instead of right.
for f in leetCodePreviewProvider.js leetCodeSolutionProvider.js; do
  sed -i '/title: "Description",\|title: "Solution",/,/viewColumn/ s/ViewColumn\.Two/ViewColumn.One/' "$src/webview/$f"
done

# Test and submit results: left column, so they do not cover the code.
sed -i '/title: "Submission",/,/viewColumn/ s/ViewColumn\.Two/ViewColumn.One/' "$src/webview/leetCodeSubmissionProvider.js"

echo "Patched $ext"
grep -n "viewColumn: vscode.ViewColumn" "$src/commands/show.js"
grep -n -A1 'title: "Description"\|title: "Solution"\|title: "Submission"' "$src"/webview/*.js | grep viewColumn
echo "Reload the VS Code window to apply."
