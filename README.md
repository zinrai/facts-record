# facts-record

facts-record is the form of a record: the line every producer of the facts
family prints, such as [hostfacts](https://github.com/zinrai/hostfacts),
and [facts-inventory](https://github.com/zinrai/facts-inventory) receives.
It is [record.schema.json](record.schema.json) (JSON Schema 2020-12), the
contract, and a Go package that carries it. Why the family is built this
way is in [facts-design](https://github.com/zinrai/facts-design).

A record is one kind of facts about one host:

```
{"kind":"dmi","kind_version":1,"host":"node01","machine_id":"0123456789abcdef0123456789abcdef","generated_at":"2026-12-01T10:26:31Z","producer":"hostfacts","producer_version":"1.2.3","data":{...}}
```

`host` and `machine_id` name the host, read from its
`/proc/sys/kernel/hostname` and `/etc/machine-id`; records with the same
`machine_id` are about the same host, whoever printed them. `data` is the
producer's own, an object of the shape its `kind` and `kind_version` give;
the contract says nothing else of it. Records are written one a line, so
that concatenating the output of several producers merges it.

## Printing records

Every line a producer prints conforms to
[record.schema.json](record.schema.json), carries no property outside
`data` that the contract does not have, and reads `host` and `machine_id`
from the files above.

Within a `kind_version`, properties of `data` are only added. Removing or
renaming one, or changing what it means, raises the `kind_version` of that
kind alone.

In Go, require this module and build each record as a `Record`, with the
host read by `ReadIdentity`:

```bash
$ go get github.com/zinrai/facts-record@v0.1.0
```

```go
host, machineID, err := record.ReadIdentity("/")
if err != nil {
	return err
}
r := record.Record{
	Kind: "raid", KindVersion: 1, Host: host, MachineID: machineID,
	GeneratedAt: time.Now().UTC().Format(time.RFC3339),
	Producer: "raid-wrapper", ProducerVersion: version, Data: facts,
}
```

`record.Schema` is record.schema.json of the version required, for tests to
check the output against.

In another language, take record.schema.json of a release, such as
`https://raw.githubusercontent.com/zinrai/facts-record/v0.1.0/record.schema.json`,
and check the output against it.

## Reading records

Ignore properties and kinds you do not know, in a record and in its `data`.
The schema a producer has for its `data` rejects unknown properties so that
the producer's tests catch one it did not mean to print; whoever reads a
record and checked it the same way would break when a property is added.

## License

This project is licensed under the [MIT License](./LICENSE).
