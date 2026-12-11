package record

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const fakeMachineID = "0123456789abcdef0123456789abcdef"

func TestRecordOfTheIdentityReadConformsToSchema(t *testing.T) {
	host, machineID := mustReadIdentity(t, fakeHost(t))
	r := Record{
		Kind: "raid", KindVersion: 1, Host: host, MachineID: machineID, GeneratedAt: "2026-12-01T10:26:31Z",
		Producer: "raid-wrapper", ProducerVersion: "1.2.3", Data: map[string]any{"controllers": []any{}},
	}

	if err := validate(t, r); err != nil {
		t.Errorf("%#v", err)
	}
}

// Record and Schema are two statements of one form; a property the type
// lacks would fail facts-inventory, and one Schema lacks would be printed
// without the contract saying what it is.
func TestRecordHasEveryPropertySchemaRequiresAndNoOther(t *testing.T) {
	schema := mustReadSchema(t)
	var required []string
	for _, p := range schema["required"].([]any) {
		required = append(required, p.(string))
	}
	var defined []string
	for p := range schema["properties"].(map[string]any) {
		defined = append(defined, p)
	}
	var fields []string
	for f := range reflect.TypeFor[Record]().Fields() {
		fields = append(fields, strings.Split(f.Tag.Get("json"), ",")[0])
	}
	slices.Sort(required)
	slices.Sort(defined)
	slices.Sort(fields)

	if !slices.Equal(fields, required) || !slices.Equal(fields, defined) {
		t.Errorf("Record has %v; Schema requires %v and defines %v", fields, required, defined)
	}
}

// The producers on every host, facts-inventory and whatever reads from it
// are never replaced at one moment. These eight are what every producer in use
// prints and every reader relies on: one more to require would refuse
// the records of each host whose producer was not replaced yet, and one
// fewer would break whoever reads it. What a record is to tell besides
// is added as a property it may leave out, or is another kind.
func TestSchemaRequiresTheEightPropertiesAndNoOther(t *testing.T) {
	var required []string
	for _, p := range mustReadSchema(t)["required"].([]any) {
		required = append(required, p.(string))
	}
	slices.Sort(required)

	want := []string{"data", "generated_at", "host", "kind", "kind_version", "machine_id", "producer", "producer_version"}
	if !slices.Equal(required, want) {
		t.Errorf("Schema requires %v, want %v", required, want)
	}
}

// For the same reason whoever reads a record ignores a property it does
// not know: a Schema that refused one would refuse, in every reader that
// follows it, the records of a producer that follows a later one.
func TestRecordWithAPropertySchemaDoesNotHaveConforms(t *testing.T) {
	line := `{"kind":"raid","kind_version":1,"host":"node01","machine_id":"` + fakeMachineID + `","generated_at":"2026-12-01T10:26:31Z","producer":"raid-wrapper","producer_version":"1.2.3","data":{},"site":"tokyo"}`

	if err := validateJSON(t, []byte(line)); err != nil {
		t.Errorf("%#v", err)
	}
}

func TestRecordWithoutAPropertySchemaRequiresDoesNotConform(t *testing.T) {
	line := `{"kind":"raid","kind_version":1,"host":"node01","generated_at":"2026-12-01T10:26:31Z","producer":"raid-wrapper","producer_version":"1.2.3","data":{}}`

	if err := validateJSON(t, []byte(line)); err == nil {
		t.Error("a record without machine_id conforms")
	}
}

func TestEmptyHostnameStopsTheRead(t *testing.T) {
	root := fakeHost(t)
	writeFile(t, filepath.Join(root, "proc/sys/kernel/hostname"), "\n")

	_, _, err := ReadIdentity(root)

	if err == nil || !strings.Contains(err.Error(), "hostname is empty") {
		t.Errorf("err = %v, want one saying the hostname is empty", err)
	}
}

// "uninitialized" is what systemd leaves in the file until first boot ends.
func TestMachineIDThatIsNotOneStopsTheRead(t *testing.T) {
	root := fakeHost(t)
	writeFile(t, filepath.Join(root, "etc/machine-id"), "uninitialized\n")

	_, _, err := ReadIdentity(root)

	if err == nil || !strings.Contains(err.Error(), "does not hold a machine ID") {
		t.Errorf("err = %v, want one naming etc/machine-id", err)
	}
}

func mustReadIdentity(t *testing.T, root string) (string, string) {
	t.Helper()
	host, machineID, err := ReadIdentity(root)
	if err != nil {
		t.Fatal(err)
	}
	return host, machineID
}

func validate(t *testing.T, r Record) error {
	t.Helper()
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return validateJSON(t, b)
}

// validateJSON returns a *jsonschema.ValidationError; format it with %#v to
// see every failing location, not only the root.
func validateJSON(t *testing.T, line []byte) error {
	t.Helper()
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(Schema))
	if err != nil {
		t.Fatal(err)
	}
	c := jsonschema.NewCompiler()
	c.AssertFormat()
	if err := c.AddResource("record.schema.json", doc); err != nil {
		t.Fatal(err)
	}
	schema, err := c.Compile("record.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(line))
	if err != nil {
		t.Fatal(err)
	}
	return schema.Validate(instance)
}

func mustReadSchema(t *testing.T) map[string]any {
	t.Helper()
	var schema map[string]any
	if err := json.Unmarshal(Schema, &schema); err != nil {
		t.Fatal(err)
	}
	return schema
}

// fakeHost returns a root holding the files ReadIdentity reads.
func fakeHost(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "proc/sys/kernel/hostname"), "node01\n")
	writeFile(t, filepath.Join(root, "etc/machine-id"), fakeMachineID+"\n")
	return root
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
