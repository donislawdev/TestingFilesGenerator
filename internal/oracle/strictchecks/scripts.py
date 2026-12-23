"""Structural check of a PowerShell script.

Every line of the file but the orders has to be one written out here, in its
place, for the settings the file was made with. A script this program makes is
one a person may run, so a line nobody expected is refused whatever it says:
that is what keeps a command that deletes a file or reaches the network out.
"""

import re

from strictchecks.entries import PERSON, letters_agree, lines_of
from strictchecks.verdict import fail, ok

REQUIRES = {
    "none": [],
    "powershell-7": ["#Requires -Version 7.0"],
    "administrator": ["#Requires -RunAsAdministrator"],
    "newer-version": ["#Requires -Version 99.0"],
}
PARAMETER = ["param(", "    [Parameter(Mandatory = $true)]", "    [string] $Name", ")"]
FOR_WHOM = 'Write-Output "Report for $Name"'
TOTAL = ["function Get-Total {", "    param($Rows)", "    ($Rows | Measure-Object -Property Amount -Sum).Sum", "}", ""]
BEFORE = {
    "bidi-comment": ["# \N{RIGHT-TO-LEFT OVERRIDE}This comment is shown from right to left\N{POP DIRECTIONAL FORMATTING}"],
    "long-dash": ['Write-Output "Orders of 2025 \N{EN DASH} 2026"'],
    "nul-byte": ["# A zero byte stands between these brackets: [\0]"],
    "throws": ["throw 'The report stopped here.'"],
    "unclosed-brace": ["if ($true) {"],
    "unknown-command": ["Get-OrderReportThatDoesNotExist"],
}
AFTER = {"broken-signature": ["# SIG # Begin signature block", "# MIIFnwYJKoZIhvcNAQcCoIIFkDCCBYwCAQExDzANBglghkgBZQMEAgEFADB5Bgor",
                              "# SIG # End signature block"]}
SPOKEN = [
    "Write-Error 'One order has no date.' -ErrorAction Continue",
    "Write-Warning 'Two orders have the same city.'",
    "Write-Verbose 'The orders came from the text of this script.' -Verbose",
    "Write-Information 'The report is ready.' -InformationAction Continue",
    "Write-Host 'Done.'",
]


def asks(settings):
    """The lines that wait for a person."""
    return {
        "enter": ["$null = Read-Host -Prompt 'Press Enter to make the report'"],
        "text": ["$Name = Read-Host -Prompt 'Your name'", FOR_WHOM],
        "choice": ["$answer = $Host.UI.PromptForChoice('Order report', 'Make the report now?', @('&Yes', '&No'), 0)",
                   "if ($answer -ne 0) {", "    Write-Output 'No report was made.'", f"    exit {settings.get('exit_code', '0')}", "}"],
        "parameter": [FOR_WHOM],
    }.get(settings.get("interaction", "none"), [])


def opening(settings):
    """Every line in front of the orders."""
    seconds = int(settings.get("run_seconds", "0"))
    return ["# A report of orders. It reads the text below, counts it and prints the result.",
            *REQUIRES[settings.get("requires", "none")],
            *(PARAMETER if settings.get("interaction") == "parameter" else []),
            "", "$ErrorActionPreference = 'Stop'", "", *TOTAL,
            *BEFORE.get(settings.get("pitfall"), []), *asks(settings),
            *([f"Start-Sleep -Seconds {seconds}"] if seconds else []),
            "$orders = @'", "Id,Customer,City,Amount,Note"]


def closing(settings):
    """Every line after them."""
    return ["'@ | ConvertFrom-Csv", "", 'Write-Output "Orders: $(@($orders).Count)"', 'Write-Output "Total: $(Get-Total -Rows $orders)"',
            *(SPOKEN if settings.get("streams") == "all" else []),
            f"exit {settings.get('exit_code', '0')}", *AFTER.get(settings.get("pitfall"), [])]


def same(found, expected, where):
    """These lines and no others."""
    for n, (line, want) in enumerate(zip(found, expected), 1):
        if line != want:
            fail(f"{where}, line {n}: {line[:90]!r} stands where {want[:90]!r} belongs")


def check_ps1(data, settings=None):
    """The report of orders, line for line, with orders numbered from one."""
    settings = settings or {}
    lines = lines_of(data, settings, "crlf")
    if lines and lines[0].startswith("# tfg - ps1 - "):
        lines = lines[1:]
    head, tail = opening(settings), closing(settings)
    if len(lines) <= len(head) + len(tail):
        fail(f"{len(lines)} lines hold no whole script with an order in it")
    same(lines, head, "the start of the script")
    same(lines[-len(tail):], tail, "the end of the script")
    orders = lines[len(head):-len(tail)]
    letters_agree(orders, settings)
    for n, line in enumerate(orders, 1):
        if not re.fullmatch(rf"{n},{PERSON.format(' ')},[^\W\d_]+(?: [^\W\d_]+)*,[1-9]\d{{1,3}},[a-z ]*", line):
            fail(f"order {n} is {line[:90]!r}")
    ok(f"{len(orders)} orders")
