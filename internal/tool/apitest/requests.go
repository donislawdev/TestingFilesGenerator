package apitest

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// The notes of api-requests.
const (
	noteWritten     = "written"
	noteRequests    = "requests"
	noteRun         = "run"
	noteCodePage    = "code_page"
	noteJudge       = "judge"
	noteStatuses    = "statuses"
	noteToken       = "token"
	noteBeside      = "beside"
	noteNotWritten  = "not_written"
	noteMissing     = "missing"
	noteCannotName  = "cannot_name"
	noteCannotCarry = "cannot_carry"
	noteNoHeader    = "no_content_type"
	noteRenamed     = "renamed"
	noteNotJudged   = "not_judged"
	noteSanitized   = "sanitized"
)

// The values of the method and auth settings.
const (
	methodPost = "POST"
	methodPut  = "PUT"
	authNone   = "none"
	authBearer = "bearer"
)

func init() {
	tool.Register(tool.Descriptor{
		ID:       RequestsID,
		Effect:   tool.Writes,
		Into:     "The requests go into the folder you choose, or beside the manifest when you choose none.",
		Title:    "Send files to an API",
		Action:   "Write the requests",
		Question: "How do I send all of these files to my API?",
		Detail: "Writes the requests that send the files a manifest lists to an address, for curl, Postman, Bruno, k6 or JMeter. " +
			"Nothing is sent until you run them. Postman, Bruno, k6 and JMeter check each answer against what the manifest expects, " +
			"and for curl tfg tool api-judge does it afterwards.",
		Shows: []string{
			"the file with a request for every file of the run",
			"the command that runs it",
			"files that were left out, and why",
		},
		Inputs: []tool.Input{{
			Name: InputManifest, Kind: tool.File,
			Detail: "The manifest of the files to send. It is only read.",
		}},
		Settings: requestSettings(),
		Notes:    requestNotes(),
		Run:      runRequests,
	})
}

// requestSettings are the settings of api-requests.
func requestSettings() []format.Property {
	return []format.Property{
		{
			Name: SettingURL, Kind: format.PropertyText, Text: format.TextLong,
			Shape: "an address starting with http:// or https://",
			Detail: "The address every file is sent to, such as http://127.0.0.1:8080/upload on a server of your own. " +
				"It only goes into the file written here, and nothing connects to it until you run that file.",
		},
		{
			Name: SettingTarget, Kind: format.PropertyChoice, Choices: targetNames(), Default: targetCurl,
			Detail: "The tool that sends the requests. With curl and k6, tfg tool api-judge reads what they print. " +
				"Postman, Bruno and JMeter check the answers themselves. For Bruno a folder is written, with one file a request.",
		},
		{
			Name: SettingMethod, Kind: format.PropertyChoice, Choices: []string{methodPost, methodPut}, Default: methodPost,
			Detail: "POST sends each file in a form, under its name, the way a browser does. " +
				"PUT sends the file alone as the body, the way an upload to a signed storage address expects, and sends no name. " +
				"Files of the formats multipart and json-base64 are already whole request bodies, so they go as they are with either method, " +
				"under the Content-Type their entry in the manifest names.",
		},
		{
			Name: SettingField, Kind: format.PropertyText, Default: "file",
			Shape: "letters, digits and _ - . [ ]",
			Detail: "The name of the form field each file goes in, such as file or files[]. Only used with POST, " +
				"and not for multipart and json-base64 files, which name their own fields.",
		},
		acceptSetting(),
		rejectSetting(),
		{
			Name: SettingAuth, Kind: format.PropertyChoice, Choices: []string{authNone, authBearer}, Default: authNone,
			Detail: "With `bearer` the requests send the token from the environment variable " + tokenVariable +
				" in the Authorization header when they run. The token is never written into the file.",
		},
		{
			Name: SettingOutput, Kind: format.PropertyText, Text: format.TextFolder,
			Shape: "a folder",
			Detail: "The folder the requests are written into. Left empty, they go beside the manifest, " +
				"and tfg verify then lists them as files the run did not write.",
		},
	}
}

// acceptSetting and rejectSetting are the two settings of statuses, the same
// for writing the requests and for judging what they printed.
func acceptSetting() format.Property {
	return format.Property{
		Name: SettingAccept, Kind: format.PropertyText, Default: defaultAccept,
		Shape:  "statuses and classes separated by commas, such as 2xx or 200,201",
		Detail: "The answers that mean the server took the file.",
	}
}

func rejectSetting() format.Property {
	return format.Property{
		Name: SettingReject, Kind: format.PropertyText, Default: defaultReject,
		Shape: "statuses and classes separated by commas, such as 400,413",
		Detail: "The answers that mean the server turned the file away. 401, 403, 404, 429 and 5xx are left out on purpose, " +
			"because they say nothing about the file. Any answer in neither list is a failure with its cause named.",
	}
}

// requestNotes are the notes of api-requests.
func requestNotes() []tool.Note {
	return []tool.Note{
		{ID: noteWritten, Says: "Written:"},
		{ID: noteRequests, Says: "Requests in it:"},
		{ID: noteRun, Says: "Run them in the folder they are in:"},
		{ID: noteCodePage, Says: "Run that line in PowerShell, not in Git Bash. The curl.exe Git Bash finds " +
			"stops with error 26 at a path holding a character outside the code page of the system. Paths holding a character outside ASCII:"},
		{ID: noteJudge, Says: "Then check the answers with this command:"},
		{ID: noteStatuses, Says: "Add these statuses to that command too, because it does not read them from what the requests print:"},
		{ID: noteToken, Says: "They read the token from this environment variable when they run:"},
		{ID: noteBeside, Says: "Written beside the manifest, so a check of that folder against it names them as files the run did not write:"},
		{ID: noteNotWritten, Says: "Left out, because the run did not write them to the disk:"},
		{ID: noteMissing, Says: "Left out, because they are no longer on the disk:"},
		{ID: noteCannotName, Says: "Left out, because this tool sends a file only under its name on the disk, and these are to be sent under another:"},
		{ID: noteCannotCarry, Says: "Left out, because the file this tool reads cannot hold their path or their id as it is:"},
		{ID: noteNoHeader, Says: "Left out, because each is the whole body of a request and its entry in the manifest does not name the Content-Type to send it under:"},
		{ID: noteRenamed, Says: "Sent when they run, but this tool changes these names on the way, so the server sees them spelled differently:"},
		{ID: noteNotJudged, Says: "Sent without a check when they run, because the manifest leaves the answer to the policy of your application:"},
		{ID: noteSanitized, Says: "Checked as accepted when they run, though the manifest expects the name cleaned up, which a status cannot show:"},
	}
}

// Kit is what --json prints about a kit written.
type Kit struct {
	Manifest  string     `json:"manifest"`
	Target    string     `json:"target"`
	Files     []string   `json:"files"`
	Requests  int        `json:"requests"`
	NotJudged int        `json:"not_judged"`
	Sanitized int        `json:"sanitized"`
	Renamed   []string   `json:"renamed"`
	LeftOut   KitLeftOut `json:"left_out"`
}

// KitLeftOut are the entries of the manifest not in the kit, by why, each
// named by its path.
type KitLeftOut struct {
	NotWritten  []string `json:"not_written"`
	Missing     []string `json:"missing"`
	CannotName  []string `json:"cannot_name"`
	CannotCarry []string `json:"cannot_carry"`
	// NoHeader are request bodies whose entry names no Content-Type a header
	// can carry - an entry edited by hand, because the run always writes one.
	NoHeader []string `json:"no_content_type"`
}
