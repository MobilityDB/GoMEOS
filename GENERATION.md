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
   model's projection: every class, method, name and default string comes from `objectModel`, and it
   is the package users import, beside the flat `functions/` its methods call. An array a function
   takes or answers, as the shape's `inputArrays` and `arrayReturn` state it, is a Go slice: of the
   class of each element, or of the scalar it is. An operator the object model makes static, an
   operation with no SQL commutator onto its right operand (`receiver: none`), is a function of its
   class taking the operands in SQL order: `Raster.sub(10, r)` is `types.RasterSub(10, r)`.
   `python3 tools/objectgen.py --report` names each function the object model assigns a class and
   the object layer leaves out, with its reason.

## Who releases a value

MEOS allocates every value it answers, and the Go collector cannot see that memory, so the object
layer owns it. `XFromPointer` makes a new owner of the pointer it is given, which then releases it
once no value refers to it, through the release the class states in the object model (`rtree_free`
for an `RTree`, `rtree_nn_cursor_close` for a cursor, `meos_array_destroy` for a `MeosArray`) or
the C allocator's `free` (`functions.Free`) otherwise. `Free()` releases it at once; each method
keeps the values it hands MEOS alive until MEOS returns (`runtime.KeepAlive`). A value read as
another class shares its owner through `Cast[T](v)`, never a second `FromPointer` of the same
pointer, which would release it twice. A member that lets MEOS free a value it is handed stays in
the flat layer (the `*_free` functions), and the flag that lets MEOS consume a value
(`temporal_append_tinstant`'s `expand`) is bound to the value the SQL function binds it to
(`shape.boundArgs`).

## What is open

- Rule 3: the flat layer declares each C prototype from its catalog signature, so a cgo preamble
  includes a header only for the types it defines.
- Rule 5: `python3 tools/objectgen.py --report` lists 77 parts of the object model the object layer
  leaves to the flat layer. 45 are operators Go's one method per name cannot dispatch: 24 whose
  overloads take the same Go type (`econtains`, `acontains`), 17 whose overloads take more than
  their operand or answer different types (`edwithin` and `adwithin` take a distance; `bearing` of
  a geometry answers a float for a point and a temporal float for a temporal point), and 4 whose
  name a method of the class already has. 29 are functions that take no value of their class as
  the receiver, and 3 have no wrapper in the flat layer.
