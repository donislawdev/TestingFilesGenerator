package oracle

import "strings"

// powershell is the program the scripts are written for. It reads the whole
// script, refuses a command, a method or a type that is not on the list, and
// only then runs it with nobody to answer.
var powershell = Checker{
	Name: "powershell",
	find: inPath("pwsh"),
	args: func(p string) []string {
		// Bypass is for this one process, because Windows runs no unsigned
		// script otherwise.
		return []string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command",
			"$path = '" + strings.ReplaceAll(p, "'", "''") + "'\n" + powershellScript}
	},
	accept: expectOK("powershell"),
}

// powershellScript answers for one script. The orders and their total are
// counted here from the text of the script and compared with what it printed.
//
// Three kinds of script are read and not run: one that waits for long, one that
// asks for what this computer may not have, and one in UTF-16 without a mark,
// which no PowerShell reads. One that asks a person has to stop.
const powershellScript = `
$ErrorActionPreference = 'Stop'
function Stop-Check($why) { 'FAIL ' + ("$why" -replace '\s+', ' '); exit 1 }

$bytes = [IO.File]::ReadAllBytes($path)
$wide = if ($bytes[0] -eq 0) { 'utf-16BE' } elseif ($bytes[1] -eq 0) { 'utf-16' }
$tokens = $problems = $null
$parser = [System.Management.Automation.Language.Parser]
$ast = if ($wide) { $parser::ParseInput([Text.Encoding]::GetEncoding($wide).GetString($bytes), [ref] $tokens, [ref] $problems) }
       else { $parser::ParseFile($path, [ref] $tokens, [ref] $problems) }
if ($problems) { Stop-Check $problems[0].Message }

function Find-Part($kind) { $ast.FindAll({ $args[0].GetType().Name -in $kind }.GetNewClosure(), $true) }
$commands = @('ConvertFrom-Csv', 'Get-Total', 'Measure-Object', 'Read-Host', 'Start-Sleep', 'Write-Error', 'Write-Host',
    'Write-Information', 'Write-Output', 'Write-Verbose', 'Write-Warning')
$calls = @(Find-Part 'CommandAst')
foreach ($call in $calls) {
    if ($call.GetCommandName() -notin $commands) { Stop-Check "a command that is not on the list: $($call.Extent.Text)" }
}
$members = @(Find-Part 'MemberExpressionAst', 'InvokeMemberExpressionAst')
foreach ($m in $members) {
    if ($m.Member.Extent.Text -notin 'Count', 'Sum', 'UI', 'PromptForChoice') { Stop-Check "a member that is not on the list: $($m.Extent.Text)" }
}
foreach ($t in Find-Part 'TypeExpressionAst', 'TypeConstraintAst', 'FileRedirectionAst') {
    if ($t.Extent.Text -ne '[string]') { Stop-Check "a type or a file that is not on the list: $($t.Extent.Text)" }
}

$rows = @((Find-Part 'StringConstantExpressionAst').Where({ "$($_.StringConstantType)" -eq 'SingleQuotedHereString' })[0].Value -split '\r?\n')
$orders = $rows.Count - 1
if ($orders -lt 1) { Stop-Check 'the script holds no order' }
$total = 0
foreach ($row in $rows[1..$orders]) { $total += [int] $row.Split(',')[3] }

$sleeps = $calls.Where({ $_.GetCommandName() -eq 'Start-Sleep' })
$needs = $ast.ScriptRequirements
if ($wide -or $needs.IsElevationRequired -or $needs.RequiredPSVersion -gt $PSVersionTable.PSVersion -or
    ($sleeps.Count -and [int] $sleeps[0].CommandElements[-1].Extent.Text -gt 5)) { "OK $orders orders, read and not run"; exit 0 }

$asks = $calls.Where({ $_.GetCommandName() -eq 'Read-Host' }).Count -or $members.Where({ $_.Member.Extent.Text -eq 'PromptForChoice' }).Count -or
    $ast.ParamBlock.Count
$stopped = $null
try { $said = @(& $path 2>$null 3>$null 4>$null 6>$null) } catch { $stopped = $_ }
if ($asks) {
    if (-not $stopped) { Stop-Check 'the script went on with nobody to answer it' }
    "OK $orders orders, and the script stopped to ask"; exit 0
}
if ($stopped) { Stop-Check $stopped }
foreach ($line in "Orders: $orders", "Total: $total") {
    if ($line -notin $said) { Stop-Check "the script did not print $line but $said" }
}
$code = (Find-Part 'ExitStatementAst')[-1].Pipeline.Extent.Text
if ("$LASTEXITCODE" -ne $code) { Stop-Check "the script ended with $LASTEXITCODE and says $code" }
"OK $orders orders, exit code $code"
exit 0
`
