package apitest

import (
	"bufio"
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/manifest"
)

// jmeterWriter writes the list of files a JMeter plan reads, one line each:
// the label of the request, the path, the type, the pattern its status has to
// match and the form field the file goes in - empty for a file sent as the
// whole body. The plan beside it is jmeterPlan.
//
// A list read a line at a time rather than a request written into the plan
// for each file, so a set of a million files is a plan of one request and a
// list JMeter never holds whole.
type jmeterWriter struct {
	w *bufio.Writer
	k kit
}

func (j *jmeterWriter) begin() error { return nil }

func (j *jmeterWriter) add(r request) error {
	label, expect := r.id+" "+r.outcome, ".*"
	switch r.outcome {
	case manifest.OutcomeReject:
		expect = regex(j.k.reject)
	case manifest.OutcomeAccept, manifest.OutcomeSanitize:
		expect = regex(j.k.accept)
	default:
		label = r.id + " not judged"
	}
	param := ""
	if j.k.post && !r.raw {
		param = j.k.field
	}
	_, err := j.w.WriteString(strings.Join([]string{tsvField(label), tsvField(r.path), tsvField(r.media), tsvField(expect), tsvField(param)}, "\t") + "\n")
	return err
}

func (j *jmeterWriter) end() error { return nil }

// tsvField is a field of the list as JMeter's CSV Data Set reads it with
// quoted data on: in double quotes, with a quote doubled, when it holds a tab
// or a quote. Measured with a tab inside a name on JMeter 5.5 and 5.6.3.
func tsvField(s string) string {
	if !strings.ContainsAny(s, "\t\"") {
		return s
	}
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

// jmeterPlan is the plan: one thread that reads the list to its end and sends
// each file, a check of the status, and the address in one variable at the
// top. The list is named from the plan's folder, which is where JMeter looks
// for it, wherever it is started.
func jmeterPlan(k kit, list string) []byte {
	var b bytes.Buffer
	jmeterTop(&b, k)
	jmeterList(&b, list)
	if k.bearer {
		jmeterToken(&b)
	}
	jmeterSampler(&b, k)
	return b.Bytes()
}

// xmlText is a value as the text of an element.
func xmlText(s string) string {
	var out bytes.Buffer
	_ = xml.EscapeText(&out, []byte(s))
	return out.String()
}

// jmeterTop is what the plan says about itself, and the plan with the address
// in its one variable.
func jmeterTop(b *bytes.Buffer, k kit) {
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	fmt.Fprintf(b, "<!-- Requests that send the files %s lists, written by tfg tool api-requests.\n", xmlText(commentSafe(k.manifest)))
	fmt.Fprintf(b, "     Run them with JMeter 5.6 or newer: jmeter -n -t %s -l results.jtl\n", xmlText(commentSafe(quotedArg(k.self))))
	b.WriteString("     JMeter 5.5 and older send a name outside ASCII as question marks.\n")
	b.WriteString("     A request the manifest does not judge is labelled not judged, and JMeter counts it as passed. -->\n")
	fmt.Fprintf(b, `<jmeterTestPlan version="1.2" properties="5.0" jmeter="5.6.3">
  <hashTree>
    <TestPlan guiclass="TestPlanGui" testclass="TestPlan" testname="tfg">
      <elementProp name="TestPlan.user_defined_variables" elementType="Arguments" guiclass="ArgumentsPanel" testclass="Arguments">
        <collectionProp name="Arguments.arguments">
          <elementProp name="tfg_url" elementType="Argument">
            <stringProp name="Argument.name">tfg_url</stringProp>
            <stringProp name="Argument.value">%s</stringProp>
            <stringProp name="Argument.metadata">=</stringProp>
          </elementProp>
        </collectionProp>
      </elementProp>
    </TestPlan>
    <hashTree>
`, xmlText(k.url))
}

// jmeterList is the one thread, which goes round until the list ends, and
// the list it reads.
func jmeterList(b *bytes.Buffer, list string) {
	fmt.Fprintf(b, `      <ThreadGroup guiclass="ThreadGroupGui" testclass="ThreadGroup" testname="files">
        <intProp name="ThreadGroup.num_threads">1</intProp>
        <intProp name="ThreadGroup.ramp_time">0</intProp>
        <stringProp name="ThreadGroup.on_sample_error">continue</stringProp>
        <elementProp name="ThreadGroup.main_controller" elementType="LoopController" guiclass="LoopControlPanel" testclass="LoopController">
          <stringProp name="LoopController.loops">-1</stringProp>
          <boolProp name="LoopController.continue_forever">false</boolProp>
        </elementProp>
      </ThreadGroup>
      <hashTree>
        <CSVDataSet guiclass="TestBeanGUI" testclass="CSVDataSet" testname="files">
          <stringProp name="filename">%s</stringProp>
          <stringProp name="fileEncoding">UTF-8</stringProp>
          <stringProp name="variableNames">label,path,media,expect,param</stringProp>
          <boolProp name="ignoreFirstLine">false</boolProp>
          <stringProp name="delimiter">\t</stringProp>
          <boolProp name="quotedData">true</boolProp>
          <boolProp name="recycle">false</boolProp>
          <boolProp name="stopThread">true</boolProp>
          <stringProp name="shareMode">shareMode.all</stringProp>
        </CSVDataSet>
        <hashTree/>
`, xmlText(list))
}

// jmeterToken is the header with the token, read from the environment when
// the plan runs and never written into it.
func jmeterToken(b *bytes.Buffer) {
	fmt.Fprintf(b, `        <HeaderManager guiclass="HeaderPanel" testclass="HeaderManager" testname="token">
          <collectionProp name="HeaderManager.headers">
            <elementProp name="" elementType="Header">
              <stringProp name="Header.name">Authorization</stringProp>
              <stringProp name="Header.value">Bearer ${__groovy(System.getenv('%s'))}</stringProp>
            </elementProp>
          </collectionProp>
        </HeaderManager>
        <hashTree/>
`, tokenVariable)
}

// jmeterSampler is the request each line of the list becomes, and the check
// of its status.
//
// The form field comes from the list. In a kit that posts a request body as
// well as files in a form, the sampler is not told to make a form at all:
// JMeter then sends a file with a field in a form and a file with none as the
// whole body, under the type of its line - measured on JMeter 5.6.3
// (docs/API-TESTING-2026-12-16.md section 11.19).
func jmeterSampler(b *bytes.Buffer, k kit) {
	method, multipart := methodPost, "true"
	if !k.post {
		method, multipart = methodPut, "false"
	}
	if k.bodies {
		multipart = "false"
	}
	fmt.Fprintf(b, `        <HTTPSamplerProxy guiclass="HttpTestSampleGui" testclass="HTTPSamplerProxy" testname="${label}">
          <stringProp name="HTTPSampler.path">${tfg_url}</stringProp>
          <stringProp name="HTTPSampler.method">%s</stringProp>
          <boolProp name="HTTPSampler.DO_MULTIPART_POST">%s</boolProp>
          <boolProp name="HTTPSampler.follow_redirects">false</boolProp>
          <boolProp name="HTTPSampler.auto_redirects">false</boolProp>
          <elementProp name="HTTPsampler.Arguments" elementType="Arguments">
            <collectionProp name="Arguments.arguments"/>
          </elementProp>
          <elementProp name="HTTPsampler.Files" elementType="HTTPFileArgs">
            <collectionProp name="HTTPFileArgs.files">
              <elementProp name="${path}" elementType="HTTPFileArg">
                <stringProp name="File.path">${path}</stringProp>
                <stringProp name="File.paramname">${param}</stringProp>
                <stringProp name="File.mimetype">${media}</stringProp>
              </elementProp>
            </collectionProp>
          </elementProp>
        </HTTPSamplerProxy>
        <hashTree>
          <ResponseAssertion guiclass="AssertionGui" testclass="ResponseAssertion" testname="status">
            <collectionProp name="Asserion.test_strings">
              <stringProp name="0">${expect}</stringProp>
            </collectionProp>
            <stringProp name="Assertion.test_field">Assertion.response_code</stringProp>
            <boolProp name="Assertion.assume_success">true</boolProp>
            <intProp name="Assertion.test_type">1</intProp>
          </ResponseAssertion>
          <hashTree/>
        </hashTree>
      </hashTree>
    </hashTree>
  </hashTree>
</jmeterTestPlan>
`, method, multipart)
}
