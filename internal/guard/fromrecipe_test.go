package guard

import (
	"reflect"
	"strings"
	"testing"

	"github.com/donislawdev/TestingFilesGenerator/internal/engine"
	"github.com/donislawdev/TestingFilesGenerator/internal/fromrecipe"
	"github.com/donislawdev/TestingFilesGenerator/internal/preset"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// keptForAMessage are the fields of a recipe target the engine is not given.
// Size is the text as it was written, and Sizes carries what it came to.
var keptForAMessage = map[string]bool{"Size": true}

// Every field of a recipe target reaches the engine.
//
// Asked one field at a time, down to the fields of a group of contents and of a
// damage: a target with that field alone set must come out unlike an empty one.
// So a field somebody adds to a recipe tomorrow is asked for without a list here
// having to name it, which is the list that was forgotten twice - the converter
// of validate lost BoundaryLimit and the one of the window lost Damage.
func TestEveryFieldOfARecipeTargetReachesTheEngine(t *testing.T) {
	asked := map[string]bool{}
	for _, f := range oneFieldAtATime(reflect.TypeOf(recipe.Target{}), "") {
		if keptForAMessage[f.name] {
			continue
		}
		asked[f.name] = true
		if lostBy(fromrecipe.Target, f.value.Interface().(recipe.Target)) {
			t.Errorf("a recipe target with %s set reaches the engine as if it were not", f.name)
		}
	}
	for _, name := range []string{"BoundaryLimit", "Damage[].ID", "Contains[].Count", "Notes.SendAs", "Range.Min"} {
		if !asked[name] {
			t.Errorf("%s was never asked about, so this walk does not reach what it is for. Asked: %d fields", name, len(asked))
		}
	}

	// The canary: the converter of 0.7.0, which dropped the damage, is caught.
	forgetful := func(in recipe.Target) engine.Target {
		out := fromrecipe.Target(in)
		out.Damage = nil
		return out
	}
	caught := 0
	for _, f := range oneFieldAtATime(reflect.TypeOf(recipe.Target{}), "") {
		if strings.HasPrefix(f.name, "Damage[]") && lostBy(forgetful, f.value.Interface().(recipe.Target)) {
			caught++
		}
	}
	if caught < 2 {
		t.Errorf("a converter that drops the damage was caught on %d of its fields, so this guard proves nothing", caught)
	}
}

// What a run records about the preset it came from is a copy, and nothing at
// all for a recipe that stands alone.
func TestARunKeepsItsOwnCopyOfThePresetRecord(t *testing.T) {
	if got := fromrecipe.Preset(nil); got != nil {
		t.Errorf("a recipe that stands alone is recorded as coming from a preset: %+v", got)
	}
	e, err := preset.Expand("size-boundaries", preset.Args{"limit": "5mb"})
	if err != nil {
		t.Fatal(err)
	}
	record := fromrecipe.Preset(e)
	if record.ID != e.Preset.ID || record.Question != e.Preset.Question ||
		!reflect.DeepEqual(record.Parameters, map[string]string(e.Settled)) || !reflect.DeepEqual(record.Defaulted, e.Defaulted) {
		t.Errorf("the record says %+v and the preset was settled as %+v, defaults %v", record, e.Settled, e.Defaulted)
	}
	if len(record.Parameters) == 0 || len(record.Defaulted) == 0 {
		t.Fatalf("the preset of this guard has to have a value given and a value defaulted, it has %+v", record)
	}
	record.Parameters["limit"] = "changed"
	record.Defaulted[0] = "changed"
	if e.Settled["limit"] == "changed" || e.Defaulted[0] == "changed" {
		t.Error("writing to the record changed the preset the window keeps for the next reading of its form")
	}
}

func lostBy(convert func(recipe.Target) engine.Target, in recipe.Target) bool {
	return reflect.DeepEqual(convert(in), convert(recipe.Target{}))
}

type oneField struct {
	name  string
	value reflect.Value
}

// oneFieldAtATime is a value of a type for every field in it that holds
// something, with that one set and the rest left alone.
func oneFieldAtATime(of reflect.Type, name string) []oneField {
	wrap := func(inner []oneField, into func(reflect.Value) reflect.Value) []oneField {
		for i := range inner {
			inner[i].value = into(inner[i].value)
		}
		return inner
	}
	set := reflect.New(of).Elem()
	switch of.Kind() {
	case reflect.Struct:
		var out []oneField
		for i := range of.NumField() {
			field := of.Field(i)
			// Only its own package sets an unexported field, so one of another
			// package is nothing a recipe can hold. One of the recipe's own
			// stops this walk, because it would be asked about by nobody.
			if !field.IsExported() && field.PkgPath != reflect.TypeOf(recipe.Target{}).PkgPath() {
				continue
			}
			path := field.Name
			if name != "" {
				path = name + "." + field.Name
			}
			out = append(out, wrap(oneFieldAtATime(field.Type, path), func(v reflect.Value) reflect.Value {
				whole := reflect.New(of).Elem()
				whole.Field(i).Set(v)
				return whole
			})...)
		}
		return out
	case reflect.Slice:
		return wrap(oneFieldAtATime(of.Elem(), name+"[]"), func(v reflect.Value) reflect.Value {
			return reflect.Append(reflect.New(of).Elem(), v)
		})
	case reflect.Map:
		filled := reflect.MakeMap(of)
		filled.SetMapIndex(reflect.ValueOf("key").Convert(of.Key()), reflect.ValueOf("value").Convert(of.Elem()))
		return []oneField{{name, filled}}
	case reflect.String:
		set.SetString("x")
	case reflect.Bool:
		set.SetBool(true)
	case reflect.Int, reflect.Int64:
		set.SetInt(7)
	default:
		panic("a recipe target holds a " + of.String() + " at " + name + ", which this guard does not know how to fill")
	}
	return []oneField{{name, set}}
}
