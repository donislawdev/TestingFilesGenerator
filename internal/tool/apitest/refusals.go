package apitest

import (
	"errors"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// Each refusal says what happened, why it is refused, and what to do
// instead (D6), in the shape every tool shares (tool.Said).

// URLError is an address a kit cannot send to as written.
type URLError struct {
	Given   string
	Problem string
	// Char is the character no address may hold, for that problem.
	Char rune
}

// AboutSetting is the setting this is about.
func (e *URLError) AboutSetting() string { return SettingURL }

func (e *URLError) what() core.Said {
	switch e.Problem {
	case urlMissing:
		return core.Says("apitest.NoAddressWasGiven", "no address was given")
	case urlScheme:
		return core.Says("apitest.DoesNotStartWithHttp", "%q does not start with http:// or https://", core.A("Given", e.Given))
	case urlNoHost:
		return core.Says("apitest.NamesNoServer", "%q names no server", core.A("Given", e.Given))
	case urlCredentials:
		return core.Says("apitest.HoldsANameOrPassword", "%q holds a name or a password before the server", core.A("Given", e.Given))
	case urlNoName:
		return core.Says("apitest.EndsWithoutAName", "%q ends without the name the file is stored under", core.A("Given", e.Given))
	case urlPort:
		return core.Says("apitest.NamesAPortThatIsNot", "%q names a port that is not a number from 1 to 65535", core.A("Given", e.Given))
	}
	return core.Says("apitest.HoldsACharacter", "%q holds %q, which no address may hold as it is", core.A("Given", e.Given), core.A("Char", string(e.Char)))
}

func (e *URLError) why() core.Said {
	switch e.Problem {
	case urlMissing:
		return core.Says("apitest.EveryRequestIsSentToIt", "every request in the file is sent to it")
	case urlScheme:
		return core.Says("apitest.AFileIsUploadedOverHttp", "a file is uploaded over HTTP, and the four tools speak nothing else")
	case urlNoHost, urlPort:
		return core.Says("apitest.ARequestNeedsAServer", "a request needs a server and a port it can reach, and every request would stop here before sending a file")
	case urlCredentials:
		return core.Says("apitest.TheFileIsTextPeopleCommit", "the file written is text people keep and share, so a password in it would be shared too")
	case urlNoName:
		return core.Says("apitest.CurlAddsTheNameOfTheFile", "curl adds the name of each file to such an address when it sends the file alone, so it would go somewhere else")
	}
	return core.Says("apitest.ItWouldBeSentSomewhereElse", "encoding it here would send the files somewhere you did not write")
}

func (e *URLError) instead() core.Said {
	switch e.Problem {
	case urlCredentials:
		return core.Says("apitest.UseAuthBearer", "leave them out, and give a token with the auth setting set to bearer and the environment variable %s", core.A("Variable", tokenVariable))
	case urlNoName:
		return core.Says("apitest.EndTheAddressWithAName", "end the address with the name to store the file under, or use POST")
	case urlCharacter:
		return core.Says("apitest.EncodeItYourself", "write the address encoded the way it is to be sent, such as %%20 for a space")
	}
	return core.Says("apitest.GiveAnAddress", "give the whole address, such as http://127.0.0.1:8080/upload")
}

func (e *URLError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *URLError) Said() core.Said { return tool.Said(e.what(), e.why(), e.instead()) }

// Class says this is a mistake in the request.
func (e *URLError) Class() tool.Class { return tool.Asked }

// FieldError is a form field name a kit cannot write as it is.
type FieldError struct {
	Given string
}

// AboutSetting is the setting this is about.
func (e *FieldError) AboutSetting() string { return SettingField }

func (e *FieldError) what() core.Said {
	return core.Says("apitest.IsNotAFieldName", "%q is not a name of a form field that every kind of requests can hold as it is", core.A("Given", e.Given))
}

func (e *FieldError) why() core.Said {
	return core.Says("apitest.AFieldNameIsPartOfEveryRequest", "the field name goes into every request, and a quote, an equals sign or a semicolon would end it early in some of the four tools")
}

func (e *FieldError) instead() core.Said {
	return core.Says("apitest.UseLettersDigits", "use letters, digits and _ - . [ ], up to 100 of them, such as file or files[]")
}

func (e *FieldError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *FieldError) Said() core.Said { return tool.Said(e.what(), e.why(), e.instead()) }

// Class says this is a mistake in the request.
func (e *FieldError) Class() tool.Class { return tool.Asked }

// CodesError is a setting of statuses that names something else.
type CodesError struct {
	Setting string
	Given   string
}

// AboutSetting is the setting this is about.
func (e *CodesError) AboutSetting() string { return e.Setting }

func (e *CodesError) what() core.Said {
	return core.Says("apitest.IsNotAStatus", "%q is not a status or a class of them", core.A("Given", e.Given))
}

func (e *CodesError) why() core.Said {
	return core.Says("apitest.AStatusIsWrittenExactly", "a status is written exactly, so the requests mean the same in every tool that reads them")
}

func (e *CodesError) instead() core.Said {
	return core.Says("apitest.WriteStatuses", "write three digit statuses from 100 to 599 and classes such as 2xx, separated by commas")
}

func (e *CodesError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *CodesError) Said() core.Said { return tool.Said(e.what(), e.why(), e.instead()) }

// Class says this is a mistake in the request.
func (e *CodesError) Class() tool.Class { return tool.Asked }

// OverlapError is a status both settings name.
type OverlapError struct {
	Code int
}

// AboutSetting is the setting this is about.
func (e *OverlapError) AboutSetting() string { return SettingReject }

func (e *OverlapError) what() core.Said {
	return core.Says("apitest.IsInBothSettings", "%d is both an answer that accepts and one that refuses", core.A("Code", e.Code))
}

func (e *OverlapError) why() core.Said {
	return core.Says("apitest.ItWouldPassEitherWay", "a file answered with it would pass whichever the manifest expects, so nothing would be tested")
}

func (e *OverlapError) instead() core.Said {
	return core.Says("apitest.TakeItOutOfOne", "take it out of the statuses that accept or out of those that refuse")
}

func (e *OverlapError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *OverlapError) Said() core.Said { return tool.Said(e.what(), e.why(), e.instead()) }

// Class says this is a mistake in the request.
func (e *OverlapError) Class() tool.Class { return tool.Asked }

// OutputError is a folder for the kit that is not one it can be written
// into.
type OutputError struct {
	Path string
	// Missing is a folder that is not there, and OtherDrive one on another
	// drive than the manifest, which no path in a kit can reach.
	Missing, OtherDrive bool
}

// AboutSetting is the setting this is about.
func (e *OutputError) AboutSetting() string { return SettingOutput }

func (e *OutputError) what() core.Said {
	switch {
	case e.Missing:
		return core.Says("apitest.ThereIsNoFolder", "there is no folder %s", core.A("Path", e.Path))
	case e.OtherDrive:
		return core.Says("apitest.IsOnAnotherDrive", "%s is on another drive than the manifest", core.A("Path", e.Path))
	}
	return core.Says("apitest.IsNotAFolder", "%s is not a folder", core.A("Path", e.Path))
}

func (e *OutputError) why() core.Said {
	if e.OtherDrive {
		return core.Says("apitest.APathInTheKitStartsInItsFolder", "every path in the requests starts in their folder, and no such path reaches another drive")
	}
	return core.Says("apitest.TheRequestsAreWrittenIntoIt", "the requests are written into it, and a folder is not made for them")
}

func (e *OutputError) instead() core.Said {
	return core.Says("apitest.NameAFolderThatIsThere", "name a folder that is there, on the drive of the manifest, or leave the setting empty to write beside the manifest")
}

func (e *OutputError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *OutputError) Said() core.Said { return tool.Said(e.what(), e.why(), e.instead()) }

// Class says this is a mistake in the request.
func (e *OutputError) Class() tool.Class { return tool.Asked }

// KitExistsError is a file already where a kit would be written.
type KitExistsError struct {
	Path string
}

// AboutSetting is the setting this is about.
func (e *KitExistsError) AboutSetting() string { return SettingOutput }

func (e *KitExistsError) what() core.Said {
	return core.Says("apitest.IsAlreadyThere", "%s is already there, so nothing was written", core.A("Path", e.Path))
}

func (e *KitExistsError) why() core.Said {
	return core.Says("apitest.AFileIsNeverWrittenOver", "a file is never written over, and this one may hold requests somebody changed by hand")
}

func (e *KitExistsError) instead() core.Said {
	return core.Says("apitest.MoveItAway", "move it away, or write into another folder with the output setting")
}

func (e *KitExistsError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *KitExistsError) Said() core.Said { return tool.Said(e.what(), e.why(), e.instead()) }

// Class says the request was fine and the folder is not in the state it needs.
func (e *KitExistsError) Class() tool.Class { return tool.Reading }

// NothingToSendError is a manifest none of whose files a kit could send.
type NothingToSendError struct {
	Manifest string
	LeftOut  int
	// Reason is the note most of them would have been named under, Count
	// how many that is, and First the first of those.
	Reason string
	Count  int
	First  string
}

// AboutSetting is the input this is about.
func (e *NothingToSendError) AboutSetting() string { return InputManifest }

func (e *NothingToSendError) what() core.Said {
	if e.LeftOut == 0 {
		return core.Says("apitest.ListsNoFiles", "%s lists no files", core.A("Manifest", e.Manifest))
	}
	return core.Says("apitest.ListsNoFileThatCanBeSent", "%s lists %s and none of them can be sent", core.A("Manifest", e.Manifest),
		core.A("Files", core.SaysN("apitest.Files", "%d file", "%d files", core.A("Count", e.LeftOut))))
}

func (e *NothingToSendError) why() core.Said {
	switch e.Reason {
	case noteMissing:
		return core.SaysN("apitest.NoLongerOnTheDisk", "%d of them is no longer on the disk: %s",
			"%d of them are no longer on the disk, the first %s", core.A("Count", e.Count), core.A("First", e.First))
	case noteNotWritten:
		return core.SaysN("apitest.NotWrittenToTheDisk", "%d of them was not written to the disk by its run: %s",
			"%d of them were not written to the disk by their run, the first %s", core.A("Count", e.Count), core.A("First", e.First))
	case noteCannotName:
		return core.SaysN("apitest.ToGoUnderAnotherName", "%d of them is to be sent under a name other than its name on the disk, which this tool cannot do: %s",
			"%d of them are to be sent under a name other than their name on the disk, which this tool cannot do, the first %s", core.A("Count", e.Count), core.A("First", e.First))
	case noteNoHeader:
		return core.SaysN("apitest.BodyWithNoContentType", "%d of them is the whole body of a request and its entry names no Content-Type to send it under: %s",
			"%d of them are the whole body of a request and their entries name no Content-Type to send them under, the first %s", core.A("Count", e.Count), core.A("First", e.First))
	case noteCannotCarry:
		return core.SaysN("apitest.PathTheFileCannotHold", "%d of them has a path or an id the file of this tool cannot hold as it is: %s",
			"%d of them have a path or an id the file of this tool cannot hold as it is, the first %s", core.A("Count", e.Count), core.A("First", e.First))
	}
	return core.Says("apitest.RequestsWithoutAFileTestNothing", "requests that send no file would test nothing, and would look as if they had")
}

func (e *NothingToSendError) instead() core.Said {
	switch e.Reason {
	case noteMissing:
		return core.Says("apitest.CheckTheFilesAreStillThere", "check that the files are still where the manifest says")
	case noteNotWritten:
		return core.Says("apitest.GiveARunThatWroteItsFiles", "give the manifest of a run that wrote its files to the disk")
	case noteCannotName:
		return core.Says("apitest.ChooseCurlOrK6ForAnyName", "choose curl or k6, which send a file under any name")
	case noteNoHeader:
		return core.Says("apitest.GiveTheManifestTheRunWrote", "give the manifest its run wrote, where every request body names its Content-Type")
	case noteCannotCarry:
		return core.Says("apitest.ChooseCurlOrK6ForAnyPath", "choose curl or k6, which hold any path, and check that the ids in the manifest are the ones its run wrote")
	}
	return core.Says("apitest.GenerateFilesFirst", "generate the files first, and give the manifest written beside them")
}

func (e *NothingToSendError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *NothingToSendError) Said() core.Said { return tool.Said(e.what(), e.why(), e.instead()) }

// Class says the request was fine and the files are not what it needs.
func (e *NothingToSendError) Class() tool.Class { return tool.Reading }

// TooManyError is a kit past what its tool can run: requests for Postman and
// Bruno, bytes of files for k6.
type TooManyError struct {
	Target    string
	Most      int
	MostBytes int64
}

// AboutSetting is the setting this is about.
func (e *TooManyError) AboutSetting() string { return SettingTarget }

func (e *TooManyError) what() core.Said {
	switch {
	case e.MostBytes > 0:
		return core.Says("apitest.TheFilesComeToMoreThan", "the files come to more than %s, the most a k6 script is written for", core.A("Most", core.Bytes(e.MostBytes)))
	case e.Target == targetBruno:
		return core.Says("apitest.MoreRequestsThanBruno", "the manifest has more files to send than %d, the most a Bruno collection is written with", core.A("Most", e.Most))
	}
	return core.Says("apitest.MoreRequestsThan", "the manifest has more files to send than %d, the most a Postman collection is written with", core.A("Most", e.Most))
}

func (e *TooManyError) why() core.Said {
	switch {
	case e.MostBytes > 0:
		return core.Says("apitest.K6ReadsEveryFileFirst", "k6 reads every file before the first request and needs about five times their size in memory")
	case e.Target == targetBruno:
		return core.Says("apitest.BrunoKeepsEveryRequest", "the Bruno CLI keeps every request of a run in memory, about 40 KB each")
	}
	return core.Says("apitest.NewmanKeepsEveryRequest", "Newman keeps every request of a run in memory, about 45 KB each")
}

func (e *TooManyError) instead() core.Said {
	return core.Says("apitest.ChooseCurl", "choose curl, which reads each file as it sends it, or split the run into smaller ones")
}

func (e *TooManyError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *TooManyError) Said() core.Said { return tool.Said(e.what(), e.why(), e.instead()) }

// Class says this is a request the chosen tool cannot run.
func (e *TooManyError) Class() tool.Class { return tool.Asked }

// NotAFileError is an input that names something other than a file.
type NotAFileError struct {
	Path      string
	Directory bool
	Input     string
}

// AboutSetting is the input this is about.
func (e *NotAFileError) AboutSetting() string { return e.Input }

func (e *NotAFileError) what() core.Said {
	if e.Directory {
		return core.Says("apitest.IsAFolder", "%s is a folder", core.A("Path", e.Path))
	}
	return core.Says("apitest.IsNotAFile", "%s is not a file but a device, a pipe or a socket", core.A("Path", e.Path))
}

func (e *NotAFileError) why() core.Said {
	if e.Input == InputResults {
		return core.Says("apitest.ResultsAreOneFile", "the results are one file of what the requests printed")
	}
	return core.Says("apitest.AManifestIsOneFile", "a manifest is one file, the one written beside the files it lists")
}

func (e *NotAFileError) instead() core.Said {
	return core.Says("apitest.NameTheFile", "name the file itself, such as %s", core.A("Example", exampleOf(e.Input)))
}

func (e *NotAFileError) Error() string { return e.Said().String() }

// Unwrap is the refusal every reader shares, so a check that asks whether a
// pipe was turned away finds this one too.
func (e *NotAFileError) Unwrap() error {
	return &core.NotRegularError{Path: e.Path, Directory: e.Directory}
}

// Said is the whole refusal, for a window that says it in its own language.
func (e *NotAFileError) Said() core.Said { return tool.Said(e.what(), e.why(), e.instead()) }

// Class says this is a mistake in the request.
func (e *NotAFileError) Class() tool.Class { return tool.Asked }

// exampleOf is a file name an input is usually given.
func exampleOf(input string) string {
	if input == InputResults {
		return "results.txt"
	}
	return "manifest.json"
}

// NoResultsError is a file of results with no line a kit prints.
type NoResultsError struct {
	Path string
	// Unreadable is how many lines start like a result and cannot be read.
	Unreadable int
}

// AboutSetting is the input this is about.
func (e *NoResultsError) AboutSetting() string { return InputResults }

func (e *NoResultsError) what() core.Said {
	if e.Unreadable > 0 {
		return core.Says("apitest.HoldsNoResultItCanRead", "%s holds no line of results that can be read, and %s that start like one and cannot be",
			core.A("Path", e.Path), core.A("Lines", core.SaysN("apitest.Lines", "%d line", "%d lines", core.A("Count", e.Unreadable))))
	}
	return core.Says("apitest.HoldsNoResult", "%s holds no line of results", core.A("Path", e.Path))
}

func (e *NoResultsError) why() core.Said {
	return core.Says("apitest.ALineOfResultsStartsWith", "a line of results starts with %q and a tab, and without one there is no answer to check, which is not the same as every file passing", core.A("Prefix", strings.TrimSuffix(resultPrefix, "\t")))
}

func (e *NoResultsError) instead() core.Said {
	return core.Says("apitest.RunThemAsWritingThemShows", "run the requests the way writing them shows, which keeps what they print in results.txt, and give that file")
}

func (e *NoResultsError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *NoResultsError) Said() core.Said { return tool.Said(e.what(), e.why(), e.instead()) }

// Class says the request was fine and the file is not what it needs.
func (e *NoResultsError) Class() tool.Class { return tool.Reading }

// OtherManifestError is a file of results none of whose lines names a file
// of the manifest it is judged against.
type OtherManifestError struct {
	Results, Manifest string
	Lines             int
}

// AboutSetting is the input this is about.
func (e *OtherManifestError) AboutSetting() string { return InputResults }

func (e *OtherManifestError) what() core.Said {
	return core.Says("apitest.NoResultNamesAFileOf", "%s holds %s and none of them names a file %s lists", core.A("Results", e.Results),
		core.A("Lines", core.SaysN("apitest.Results", "%d result", "%d results", core.A("Count", e.Lines))), core.A("Manifest", e.Manifest))
}

func (e *OtherManifestError) why() core.Said {
	return core.Says("apitest.TheyComeFromAnotherRun", "they come from the requests of another manifest, so they say nothing about the files of this one")
}

func (e *OtherManifestError) instead() core.Said {
	return core.Says("apitest.GiveTheManifestTheRequestsCameFrom", "give the manifest the requests were written from")
}

func (e *OtherManifestError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *OtherManifestError) Said() core.Said { return tool.Said(e.what(), e.why(), e.instead()) }

// Class says the request was fine and the files do not belong together.
func (e *OtherManifestError) Class() tool.Class { return tool.Reading }

// LeftBehindError is JMeter's list of files written, its plan not, and the
// list still there because removing it failed too - so the person is told of
// the half kit rather than meeting it as a name already taken next time.
type LeftBehindError struct {
	Kept  string
	Cause error
}

// AboutSetting is the setting this is about.
func (e *LeftBehindError) AboutSetting() string { return SettingOutput }

func (e *LeftBehindError) what() core.Said {
	cause := core.Says("apitest.Cause", "%s", core.A("Cause", e.Cause.Error()))
	if s, ok := e.Cause.(interface{ Said() core.Said }); ok {
		cause = s.Said()
	}
	return core.Says("apitest.ThePlanWasNotWritten", "the plan that reads %s was not written (%s), and removing the list again failed as well",
		core.A("Kept", e.Kept), core.A("Cause", cause))
}

func (e *LeftBehindError) why() core.Said {
	return core.Says("apitest.AListIsHalfAKit", "a list without its plan is of no use, and it would be in the way of the next one")
}

func (e *LeftBehindError) instead() core.Said {
	return core.Says("apitest.RemoveItThenWriteAgain", "remove %s, then write the requests again", core.A("Kept", e.Kept))
}

func (e *LeftBehindError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *LeftBehindError) Said() core.Said { return tool.Said(e.what(), e.why(), e.instead()) }

// Unwrap is the error the plan met.
func (e *LeftBehindError) Unwrap() error { return e.Cause }

// Class is the class of the error the plan met, or a disk that did not
// cooperate.
func (e *LeftBehindError) Class() tool.Class {
	var c tool.Classified
	if errors.As(e.Cause, &c) {
		return c.Class()
	}
	return tool.Reading
}

// SameIDError is a manifest that lists two files under one id, which a line
// of results could not tell apart.
type SameIDError struct {
	Manifest, ID  string
	First, Second string
}

// AboutSetting is the input this is about.
func (e *SameIDError) AboutSetting() string { return InputManifest }

func (e *SameIDError) what() core.Said {
	return core.Says("apitest.ListsTwoFilesUnderOneID", "%s lists two files under the id %s: %s and %s",
		core.A("Manifest", e.Manifest), core.A("ID", e.ID), core.A("First", e.First), core.A("Second", e.Second))
}

func (e *SameIDError) why() core.Said {
	return core.Says("apitest.AResultNamesAFileByItsID", "a line of results names a file by its id, so an answer could belong to either of them")
}

func (e *SameIDError) instead() core.Said {
	return core.Says("apitest.GiveEachFileAnIDOfItsOwn", "give each file an id of its own in the manifest, as a run writes them, and write the requests again")
}

func (e *SameIDError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *SameIDError) Said() core.Said { return tool.Said(e.what(), e.why(), e.instead()) }

// Class says the request was fine and the manifest is not what it needs.
func (e *SameIDError) Class() tool.Class { return tool.Reading }

// StrayLinesError is a file of results with more lines that are not an answer
// about a file of the manifest than the judge keeps to name.
type StrayLinesError struct {
	Path string
	Most int
}

// AboutSetting is the input this is about.
func (e *StrayLinesError) AboutSetting() string { return InputResults }

func (e *StrayLinesError) what() core.Said {
	return core.Says("apitest.HoldsMoreStrayLines", "%s holds more than %s that start like a result and are not an answer about a file of the manifest",
		core.A("Path", e.Path), core.A("Lines", core.SaysN("apitest.Lines", "%d line", "%d lines", core.A("Count", e.Most))))
}

func (e *StrayLinesError) why() core.Said {
	return core.Says("apitest.RequestsPrintNoStrayLines", "the requests written from the manifest print no such lines, and this tool keeps each one to list it")
}

func (e *StrayLinesError) instead() core.Said {
	return core.Says("apitest.GiveTheResultsOfTheseRequests", "give what the requests written from this manifest printed, or the manifest they were written from")
}

func (e *StrayLinesError) Error() string { return e.Said().String() }

// Said is the whole refusal, for a window that says it in its own language.
func (e *StrayLinesError) Said() core.Said { return tool.Said(e.what(), e.why(), e.instead()) }

// Class says the request was fine and the file is not what it needs.
func (e *StrayLinesError) Class() tool.Class { return tool.Reading }
