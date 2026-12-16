package guard

import (
	"fmt"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// A refused recipe names the password it was given and never prints it.
//
// The refusal goes to a terminal and stays in CI logs. The flags kept a
// secret out of their refusal (format.PropertyValueError, Hidden), and the
// recipe reader quoted it whole - a PDF's two passwords and an archive's -
// until the review of #288 on 2026-12-16. The same refusal ended with a line
// holding a full stop and nothing else, because its reason already says what
// to change, so that is asked here too.
func TestARefusedRecipeKeepsItsPasswordsOutOfTheRefusal(t *testing.T) {
	const user, owner, archived = "SuperSecret42", "OwnerSecret77", "ZipSecret55"
	doc := "version: 1\ntargets:\n" +
		"  - id: locked\n    format: pdf\n    size: 8kb\n    properties:\n" +
		"      password: " + user + "\n      owner_password: " + owner + "\n" +
		"  - id: packed\n    format: zip\n    size: 8kb\n    properties:\n" +
		"      password: " + archived + "\n"
	_, err := recipe.Parse([]byte(doc), "r.yaml")
	if err == nil {
		t.Fatal("a recipe giving passwords to files nothing locks was read, so there was no refusal to look at")
	}
	secrets, named := []string{user, owner, archived}, []string{"password", "owner_password"}
	for _, p := range refusalProblems(err.Error(), secrets, named) {
		t.Error(p)
	}

	// The canaries: a refusal quoting a password, and one with a line of a
	// lone full stop, each has to be seen.
	if len(refusalProblems(`password cannot be "`+user+`" - it changes nothing. owner_password`, secrets, named)) == 0 {
		t.Error("canary: a refusal quoting the password was not seen")
	}
	if len(refusalProblems("password cannot be given - it changes nothing.\n  .\nowner_password", secrets, named)) == 0 {
		t.Error("canary: a refusal with a line of a lone full stop was not seen")
	}
}

// refusalProblems is what is wrong with the refusal said: a secret in it, a
// setting it should name and does not, or a line that is only a full stop.
func refusalProblems(said string, secrets, named []string) []string {
	var out []string
	for _, s := range secrets {
		if strings.Contains(said, s) {
			out = append(out, fmt.Sprintf("the refusal prints the password %q:\n%s", s, said))
		}
	}
	for _, n := range named {
		if !strings.Contains(said, n) {
			out = append(out, fmt.Sprintf("the refusal does not name %s, so nobody can tell which setting to change:\n%s", n, said))
		}
	}
	for _, line := range strings.Split(said, "\n") {
		if strings.TrimSpace(line) == "." {
			out = append(out, "a line of the refusal holds a full stop and nothing else:\n"+said)
			break
		}
	}
	return out
}
