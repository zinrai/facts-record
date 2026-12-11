// Package record is the form of a record, the line every producer of the
// facts family prints and facts-inventory receives: Schema, the contract
// itself, Record, that form as a Go type, and ReadIdentity, which reads the
// host a record is about as the contract says.
package record

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Schema is record.schema.json, the contract. Embedded, not fetched: the
// version of the contract a program follows is the version of this module
// it requires.
//
//go:embed record.schema.json
var Schema []byte

// Record is the form Schema describes. Data is the producer's own: the
// contract says only that it is an object.
type Record struct {
	Kind            string `json:"kind"`
	KindVersion     int    `json:"kind_version"`
	Host            string `json:"host"`
	MachineID       string `json:"machine_id"`
	GeneratedAt     string `json:"generated_at"`
	Producer        string `json:"producer"`
	ProducerVersion string `json:"producer_version"`
	Data            any    `json:"data"`
}

var machineIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

// ReadIdentity reads host and machine_id of the host under root, "/" for
// the running one, from the files Schema names: records read from any
// other source would not join with other producers' records of the host.
// Stop, not guess, without either: once lines are concatenated a record
// could not be told from another host's. The hostname alone does not do
// it: before provisioning every host is "localhost".
func ReadIdentity(root string) (host, machineID string, err error) {
	b, err := os.ReadFile(filepath.Join(root, "proc/sys/kernel/hostname"))
	if err != nil {
		return "", "", err
	}
	host = strings.TrimSpace(string(b))
	if host == "" {
		return "", "", errors.New("hostname is empty")
	}
	path := filepath.Join(root, "etc/machine-id")
	b, err = os.ReadFile(path)
	if err != nil {
		return "", "", err
	}
	machineID = strings.TrimSpace(string(b))
	if !machineIDPattern.MatchString(machineID) {
		return "", "", fmt.Errorf("%s does not hold a machine ID (32 hex digits, see machine-id(5))", path)
	}
	return host, machineID, nil
}
