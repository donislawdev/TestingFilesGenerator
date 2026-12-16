package preset

import (
	"fmt"
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// serverFile is one file of the set and the parameter its size comes from,
// so a refusal stands beside the box that has to change.
type serverFile struct {
	setFile
	setting string
	// delta is how far this file sits from the limit it is sized by, so a
	// refusal about the smallest size can name the limit that would work.
	delta int64
	// worked is the size of a form worked out from formCost rather than
	// planned, and nought for a file that is planned whole.
	worked int64
}

// sized is a body at one step around the body limit, from format, named by
// the step after what it is.
func (s serverSet) sized(desc format.Descriptor, what, group string, one step, props map[string]string) serverFile {
	id := what + "_" + one.id
	f := serverFile{
		setFile: setFile{
			id: id, name: s.bodyText + "_" + id + desc.Extension, group: group,
			desc: desc, props: props, size: one.size,
		},
		setting: bodyLimitParam, delta: one.size - s.body,
	}
	f.expected, f.reason = one.expectation()
	return f
}

// sizeOf is the size a form was worked out at, or what the format plans for
// a file planned whole.
func (f serverFile) sizeOf() (int64, error) {
	if f.worked > 0 {
		return f.worked, nil
	}
	return f.planned()
}

// contained is a form of count files of each bytes, named after the limit it
// sits at.
func (s serverSet) contained(id, group, limitText string, each int64, count int, field string) serverFile {
	f := serverFile{setFile: inForm(s.form, s.desc, each, count, field)}
	f.id, f.group = id, group
	f.name = limitText + "_" + id + s.form.Extension
	return f
}

// steps is the limit and one byte either side, from the set every limit
// shares, so that "under is accepted, over is refused for size_limit" is
// written once.
func steps(limit int64, text string) []step {
	return limitSet{limit: limit, limitText: text, spread: []offset{{text: "1b", bytes: 1}}}.steps()
}

func (s serverSet) requestFiles(n, each int64) []serverFile {
	props := map[string]string{bodyFileFormat: s.desc.ID}
	if n > 1 {
		props[bodyFiles] = strconv.FormatInt(n, 10)
		props[bodyFileSize] = strconv.FormatInt(each, 10)
		if s.stack.manyField != "" {
			props[bodyField] = s.stack.manyField
		}
	}
	var out []serverFile
	for _, one := range steps(s.body, s.bodyText) {
		f := s.sized(s.form, "body", requestGroup, one, props)
		if n > 2 {
			// spread worked these out to the file, and planning them whole is
			// what formCost is there to avoid. Up to two files is cheap.
			f.worked = one.size
		}
		out = append(out, f)
	}
	return out
}

// envelopeFile is one file of exactly the body limit, in a form. The form
// around it puts the request over the limit, which is the case this set is
// named after.
func (s serverSet) envelopeFile() serverFile {
	f := s.contained("file_at_body_limit", envelopeGroup, s.bodyText, s.body, 1, "")
	f.setting = bodyLimitParam
	f.expected, f.reason = step{accept: false}.expectation()
	return f
}

func (s serverSet) base64Files() []serverFile {
	var out []serverFile
	for _, one := range steps(s.body, s.bodyText) {
		if one.size < s.body {
			continue
		}
		props := map[string]string{bodyFileFormat: s.desc.ID}
		out = append(out, s.sized(s.json, "json", base64Group, one, props))
	}
	return out
}

func (s serverSet) fileFiles() []serverFile {
	var out []serverFile
	for _, one := range steps(s.file, s.fileText) {
		f := s.contained("file_"+one.id, fileGroup, s.fileText, one.size, 1, "")
		f.setting, f.delta = fileLimitParam, one.size-s.file
		f.expected, f.reason = step{accept: one.accept}.expectation()
		out = append(out, f)
	}
	return out
}

// countFiles is a form of max-files files and one of a file more, refused
// when the larger is over the body limit. The body limit would answer first,
// for the reason fileFits gives. even is where the format makes every size,
// which a refusal checks the bodies against.
func (s serverSet) countFiles(cost formCost, floor, even int64) ([]serverFile, error) {
	// Both forms in the field of several files, so the two differ by the
	// one file and nothing else. cost is worked out in that field.
	field := s.stack.manyField
	each := max(int64(countSample), floor)
	at := s.contained("files_at_limit", countGroup, s.filesText, each, s.files, field)
	over := s.contained("files_over_1", countGroup, s.filesText, each, s.files+1, field)
	at.expected = "accept"
	over.expected, over.reason = "reject", "count_limit"
	if s.stack.dropsExtraFiles {
		over.expected = "unspecified"
	}
	at.setting, over.setting = maxFilesParam, maxFilesParam
	// Two files at the size the group uses stand in for all of them: the
	// format answers for a file of that size, and formCost for how many.
	if _, err := inForm(s.form, s.desc, each, 2, field).planned(); err != nil {
		return nil, over.refusal(err)
	}
	at.worked = cost.size(int64(s.files), each)
	over.worked = cost.size(int64(s.files)+1, each)
	if over.worked <= s.body {
		return []serverFile{at, over}, nil
	}
	return nil, &ImpossibleError{
		Preset: serverLimitsID, Setting: maxFilesParam,
		Detail: core.Says("preset.CountOverTheBody",
			"the form of a file more than max-files would be %d B with %d files and over the body-limit of %d B, so your server would turn it away for its size before it counted the files",
			core.A("Form", over.worked), core.A("Files", s.files+1), core.A("Body", s.body)),
		Hint: s.roomForCount(cost, even, each, over.worked),
	}
}

// roomForCount is how to make room for the form of a file more than
// max-files: fewer files, or a body-limit that holds the form. A value is
// offered only when the bodies still spread under the file limit with it -
// fewer files leave fewer to share a body among, and a larger body needs more
// of them - and where neither does on its own, with the file-limit that
// makes it work.
func (s serverSet) roomForCount(cost formCost, even, each, form int64) core.Said {
	// The most files whose form a file over still fits the body limit:
	// cost.one + m*per + (m+1)*each <= body.
	fits := (s.body - cost.one - each) / (cost.per + each)
	lower := fits >= 1 && spreadsUnder(cost, even, s.body, s.file, fits)
	raise := spreadsUnder(cost, even, form, s.file, int64(s.files))
	switch {
	case lower && raise:
		return core.Says("preset.LowerTheMaxFilesOrRaise", "Lower the {setting} to %d, or raise the body-limit to %d B.",
			core.A("Fits", fits), core.A("Least", form))
	case lower:
		return core.Says("preset.LowerTheSettingTo", "Lower the {setting} to %d.", core.A("Fits", fits))
	case raise:
		return core.Says("preset.RaiseTheBodyLimitTo", "Raise the body-limit to %d B.", core.A("Least", form))
	}
	if least, ok := leastFileLimit(cost, even, s.file, s.body, fits); ok && fits >= 1 {
		return core.Says("preset.LowerTheMaxFilesWithAFileLimit", "Lower the {setting} to %d, with a file-limit from %d B to %d B.",
			core.A("Fits", fits), core.A("File", least), core.A("Most", s.body-cost.one-1))
	}
	if least, ok := leastFileLimit(cost, even, s.file, form, int64(s.files)); ok {
		return core.Says("preset.RaiseTheBodyLimitWithAFileLimit", "Raise the body-limit to %d B, with a file-limit from %d B to %d B.",
			core.A("Least", form), core.A("File", least), core.A("Most", form-cost.one-1))
	}
	return core.Says("preset.RaiseTheBodyLimitTo", "Raise the body-limit to %d B.", core.A("Least", form))
}

// spreadsUnder is whether the bodies at body still spread under file with at
// most most files, and always when no file limit is set.
func spreadsUnder(cost formCost, even, body, file, most int64) bool {
	return file == 0 || spreads(cost, even, body, file, most)
}

// purposeOf says what one file is for, in the instructions beside the
// manifest. size is what the file comes to, so a form's own bytes can be
// named.
func (s serverSet) purposeOf(f serverFile, size int64) string {
	return s.purposeText(f, size) + s.sentIn(f)
}

// purposeText is what one file is for, without the field it goes in.
func (s serverSet) purposeText(f serverFile, size int64) string {
	name := s.desc.Name
	carried := "one " + name + " file"
	if n, _ := strconv.Atoi(f.props[bodyFiles]); n > 1 {
		carried = fmt.Sprintf("%d %s files, each below the file-limit of %s so that only the size of the whole request is in play", n, name, s.fileText)
	}
	switch f.id {
	case "body_under_1b":
		return fmt.Sprintf("A form one byte under the body-limit of %s, carrying %s. Your server should take it - "+
			"a refusal means the limit is enforced lower than it is declared.", s.bodyText, carried)
	case "body_at_limit":
		return fmt.Sprintf("A form of exactly the body-limit, %s, carrying %s. Your server should take it. "+
			"A refusal usually means the comparison is off by one, or a kilobyte is counted as 1000 bytes where this set counts 1024.", s.bodyText, carried)
	case "body_over_1b":
		return fmt.Sprintf("A form one byte over the body-limit of %s, carrying %s. Your server should turn it away. "+
			"Some servers pass such a request on with the form emptied instead, and then the code reading it has to notice the file is missing.", s.bodyText, carried)
	case "file_at_body_limit":
		return fmt.Sprintf("One %s file of exactly the body-limit, %s, in a form. The form around the file adds %s, "+
			"so the request is over the limit and your server should turn it away. Taking it means the limit counts the file rather than the whole request.",
			name, s.bodyText, core.ExactBytes(size-s.body))
	case "json_at_limit":
		return fmt.Sprintf("A JSON body of exactly the body-limit, %s, with a %s file in base64 inside it. Your server should take it. "+
			"The file itself is about three quarters of that, because base64 makes a file a third larger.", s.bodyText, name)
	case "json_over_1b":
		return fmt.Sprintf("A JSON body one byte over the body-limit of %s, with a %s file in base64 inside it. Your server should turn it away. "+
			"The file inside is well under the limit, so a limit checked against the decoded file lets this through.", s.bodyText, name)
	case "file_under_1b":
		return fmt.Sprintf("One %s file one byte under the file-limit of %s, in a form well under the body-limit. Your server should take it.", name, s.fileText)
	case "file_at_limit":
		return fmt.Sprintf("One %s file of exactly the file-limit, %s, in a form. Your server should take it. "+
			"A refusal usually means the comparison is off by one, or a kilobyte is counted as 1000 bytes where this set counts 1024.", name, s.fileText)
	case "file_over_1b":
		return fmt.Sprintf("One %s file one byte over the file-limit of %s, in a form well under the body-limit. Your server should turn it away. "+
			"Some servers pass the request on with an error beside the file instead, PHP among them, and then the code reading the upload has to check that error.", name, s.fileText)
	case "files_at_limit":
		return fmt.Sprintf("A form with %d %s files, as many as max-files allows. Your server should take every one of them.", s.files, name)
	case "files_over_1":
		if s.stack.dropsExtraFiles {
			return fmt.Sprintf("A form with %d %s files, one more than max-files allows. %s keeps the first %d and drops the last without an error, "+
				"so whether the request is refused depends on whether your code counts what arrived.", s.files+1, name, s.stack.name, s.files)
		}
		return fmt.Sprintf("A form with %d %s files, one more than max-files allows. Your server should turn it away rather than keep some of the files.", s.files+1, name)
	}
	return ""
}

// sentIn says which field the files of a form go in when the set chose one,
// so a reader whose form names its field otherwise knows what to change.
func (s serverSet) sentIn(f serverFile) string {
	field := f.props[bodyField]
	if field == "" {
		return ""
	}
	return fmt.Sprintf(" The files go in the field %s, because %s keeps only the last of several files under one name. "+
		"Eject the recipe to send them under the name your form uses.", field, s.stack.name)
}
