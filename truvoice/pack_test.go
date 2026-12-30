package truvoice

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/phyce/OpenSAPI4/truvoice/datapack"
	"github.com/phyce/OpenSAPI4/truvoice/internal/conformance"
	"github.com/phyce/OpenSAPI4/truvoice/text"
)

const preFormatterFile = "preformatter.json"

// packWithoutPreFormatter copies the data pack without the pre-formatter's file, and without its line in the manifest
// unless listed.
func packWithoutPreFormatter(t *testing.T, listed bool) *datapack.Pack {
	t.Helper()
	folder := t.TempDir()
	if err := os.CopyFS(folder, os.DirFS(conformance.Path(t, "datapack", "truvoice"))); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(folder, preFormatterFile)); err != nil {
		t.Fatal(err)
	}
	manifest := conformance.Pack(t).Manifest
	if !listed {
		delete(manifest.Files, preFormatterFile)
	}
	data, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "manifest.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	pack, err := datapack.Open(folder)
	if err != nil {
		t.Fatal(err)
	}
	return pack
}

// TestPackWithoutPreFormatter speaks with a data pack from before the pre-formatter, as v0.2.0's is: a text in the
// spreadsheet context is left as it is, and any other text is spoken as with the whole pack.
func TestPackWithoutPreFormatter(t *testing.T) {
	older, err := Load(packWithoutPreFormatter(t, false))
	if err != nil {
		t.Fatal(err)
	}
	newer, err := Load(conformance.Pack(t))
	if err != nil {
		t.Fatal(err)
	}
	converted := func(data *Data, value string) []byte {
		t.Helper()
		engine, err := data.NewEngine(0)
		if err != nil {
			t.Fatal(err)
		}
		result, err := engine.converter.Wide(wideString(value), text.Text, 1, false)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	for _, value := range []string{"Hello there.", `\Ctx="Address"\12 Main St.`, `\Ctx="E-Mail"\To: Jane`} {
		if first, second := converted(older, value), converted(newer, value); !slices.Equal(first, second) {
			t.Errorf("%s is %q without the pre-formatter, %q with it", value, first, second)
		}
	}
	const spreadsheet = `\Ctx="Spreadsheet"\2/3`
	if result := string(converted(older, spreadsheet)); result != "\x1b[6X2/3\x00" {
		t.Errorf("%s is %q without the pre-formatter", spreadsheet, result)
	}
	if slices.Equal(converted(older, spreadsheet), converted(newer, spreadsheet)) {
		t.Errorf("%s isn't pre-formatted with the whole pack", spreadsheet)
	}
}

func TestPackWithPreFormatterMissing(t *testing.T) {
	if _, err := Load(packWithoutPreFormatter(t, true)); err == nil {
		t.Error("a pack without a file its manifest lists loaded")
	}
}
