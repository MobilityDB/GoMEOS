# GoMEOS generation

GoMEOS is a projection of the MEOS-API catalog (`meos-idl.json`), derived from MobilityDB master.
This document states the rule every MobilityDB binding follows, as MobilityDB's
`doc/contributing/generation/BINDINGS.md` writes it, and how GoMEOS meets each part of it.

## The generators

- `tools/codegen.py` writes the flat layer, the `functions/` package: one Go wrapper per catalog
  function, one file per header the catalog's `file` field names.
- `tools/objectgen.py` runs `tools/codegen.py`, then projects the catalog's object model into the
  object layer, the `types/` package.
- `tools/refresh-from-master.sh` derives the catalog and libmeos from MobilityDB master through
  MEOS-API's `refresh-binding.sh` and regenerates both packages; `tools/refresh.conf` is its last leg.

## The rule, part by part

1. **A binding binds every catalog function of an enabled family.** `tools/codegen.py` reads each
   function's `family` field (`#_family_enabled`): every family is bound unless the environment sets
   it to `OFF`, and the core always is. An entry the catalog flags `vendored` stays out. No list of
   headers or families is kept: a new family reaches `functions/` with the next catalog.
2. **A binding has two layers.** `functions/` binds every function rule 1 selects, the internal ones
   included. `types/` leaves out the functions of the `meos_internal` group: over `main` it calls
   3523 distinct flat functions and none of the 470 that `functions/meos_meos_internal*.go` wraps.
3. **A function is declared from its catalog signature.** GoMEOS departs from this part. Each Go
   wrapper is written from the catalog signature, but cgo takes the C prototype it calls through
   from the MEOS headers, which every cgo preamble includes (`functions/cgo.go`). A header is
   included by the path the catalog's `include` field states, and no install prefix is listed.
4. **A binding generates from the catalog of the MEOS it builds against.** CI derives the catalog
   and libmeos from one MobilityDB commit, master, through MEOS-API's `provision-meos` action with
   `build-libmeos: "true"` (`.github/workflows/build.yml`), and builds the generated packages against
   that libmeos; the committed `functions/` and `types/` are a snapshot for `go get`, which the job
   regenerates and reports, with a notice, when it lags master.
5. **A binding's object layer is generated from the catalog's object model.** `types/` is the object
   model's projection: every class, method, name and default string comes from `objectModel`. GoMEOS
   departs from this part too: the package at the repository root, `gomeos`, is hand-written, 31 Go
   files and the cgo bridge `cast.c`/`cast.h`, beside the generated `types/`.

## What is open

- Rule 3: the flat layer declares each C prototype from its catalog signature, so a cgo preamble
  includes a header only for the types it defines.
- Rule 5 (MobilityDB #3928, row B22): `types/` becomes the package users import, and the
  hand-written root package is removed.
