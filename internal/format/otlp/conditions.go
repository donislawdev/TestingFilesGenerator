package otlp

import (
	"slices"
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// When each setting changes a file, declared once beside it. The format
// package refuses a setting asked for where it changes nothing, a window hides
// it there, tfg formats says so on its line, and the manifest leaves out a
// pitfall that cannot reach the file - all four from these.
//
// Until 2026-12-01 the same knowledge lived in a switch over the settings that
// refused them one by one (refusals.go), which no window and no other surface
// could read: a person could pick depth beside the signal logs and learn it
// does nothing only from a red line after Generate. tools/probes/pairconflicts
// measured 29 such values here (docs/USTAWIENIA-WARUNKOWE-2026-12-01.md).

var (
	onlySpans = format.When(Signal, Traces).
			For(core.Says("otlp.ItShapesSpans", "it shapes spans"))
	onlyLogRecords = format.When(Signal, Logs).
			For(core.Says("otlp.ItShapesLogRecords", "it shapes log records"))
	onlyMetrics = format.When(Signal, Metrics).
			For(core.Says("otlp.ItShapesMetrics", "it shapes metrics"))
	// A line of metrics is one collection, so a batch is chosen only for the
	// two signals whose records are cut into batches, and only where there
	// are lines.
	onlyBatches = format.When(Formatting, RecordPerLine).And(format.When(Signal, Logs, Traces)).
			For(core.Says("otlp.OnlyLinesOfRecordsHaveBatches", "only the formatting record per line puts spans and log records into batches"))
	onlyRecordsBegin = format.When(Signal, Logs, Traces).
				For(core.Says("otlp.ItSetsHowOftenARecordBegins", "it sets how often a trace or a log record begins, and metrics are collected every interval"))
	onlyLines = format.When(Formatting, RecordPerLine).
			For(core.Says("otlp.OnlyLinesHaveOneToSpare", "only the formatting record per line can have a line with an empty batch"))
	// Ids are spelled where something names them: spans always, log records
	// while they name their trace, metrics while they carry exemplars. A test
	// of trace_context holds only beside logs and one of exemplars only beside
	// metrics with request durations, because a setting that changes nothing
	// has no value - so the signal is not repeated here.
	onlyWithIDs = format.When(Signal, Traces).Or(format.When(TraceContext, "true"), format.When(Exemplars, "true")).
			For(core.Says("otlp.ItSpellsIDs", "it spells the ids of traces and spans"))
	// An enum is written by spans and log records, and by metrics only where a
	// sum or a histogram states its temporality.
	onlyWithEnums = format.When(Signal, Logs, Traces).Or(format.When(MetricKind, kindsWhere(temporal)...)).
			For(core.Says("otlp.ItSpellsEnums", "it spells the kind of a span, the severity of a log record and the temporality of a sum or a histogram"))
	onlyAddingUp = format.When(MetricKind, kindsWhere(temporal)...).
			For(core.Says("otlp.OnlySumsAndHistogramsAddUpOverTime", "only a sum or a histogram adds up over time"))
	onlyRequestDurations = format.When(MetricKind, kindsWhere(func(i *instrument) bool { return i.exemplary })...).
				For(core.Says("otlp.OnlyRequestDurationsNameTraces", "only the durations of requests, a histogram, name the traces they were measured in"))
	onlyUtilization = format.When(MetricKind, kindsWhere(func(i *instrument) bool { return i.values == cpuUtilization })...).
			For(core.Says("otlp.OnlyTheUtilizationIsNotANumber", "only jvm.cpu.recent_utilization, a gauge, reports a value that is not a number"))
)

// temporal is whether an instrument states its aggregation temporality.
func temporal(i *instrument) bool { return i.shape.temporal() }

// kindsWhere is every metric kind with an instrument that answers yes, read
// from the table that decides what a kind writes rather than kept as a second
// list beside it - a kind added to that table is in or out of these by what it
// writes.
func kindsWhere(yes func(*instrument) bool) []string {
	var out []string
	for kind, written := range kinds {
		if slices.ContainsFunc(written, yes) {
			out = append(out, kind)
		}
	}
	slices.Sort(out)
	return out
}

// chosen is the value of each setting a condition can test, as the settings
// of one file hold it - for the manifest, which asks the declarations which
// pitfalls reach this file.
func (s settings) chosen(name string) string {
	switch name {
	case Signal:
		return s.signal
	case Formatting:
		return s.layout.name
	case TraceContext:
		return strconv.FormatBool(s.traceContext)
	case Exemplars:
		return strconv.FormatBool(s.exemplars)
	case MetricKind:
		return s.metricKind
	}
	return ""
}
