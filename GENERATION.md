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
   3523 distinct flat functions and none of the 663 that `functions/meos_meos_internal*.go` wraps.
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
   A function whose catalog signatures state the columns of its rows (`sqlSignatures[].columns`)
   answers a slice of records, one a row, or the record of its one row with whether there is one,
   as every binding does (#rows_body): the arrays MEOS fills are read inside the method, and the
   record, declared in `types/rows.go`, is a struct whose fields are the columns, in their order,
   in Go's exported spelling (`W` is `W`, `frame_id` is `FrameID`). It is named after the SQL type
   of the row, each word spelled as the class of that name spells it (`time_tfloat` is
   `TimeTFloat`, `int_tstzspanset` is `IntTsTzSpanSet`) or a type of a structure as the structure
   is (`geomval` is `GeomVal`), or after the SQL function where the row is a `record`
   (`jsonbEach` is `JsonbEach`). A field of a structure MEOS answers is read at the offset the
   catalog states. A member whose signatures over a class name several records goes to the
   classes below it, each answering its own (`TFloat.TimeSplit` answers `[]TimeTFloat`). Over
   the catalog of MobilityDB `b4b85824c2` the layer declares 67 records.
   A text is a Go string wherever it crosses, alone or as an element of an array: the flat
   layer converts a `text *` it takes or answers alone (`cstring_to_text`, `text_to_cstring`),
   and the object layer converts each element of an array of `text *` through the two helpers
   of `functions/cgo.go` that do the same (#held_element): `functions.MakeTexts` for an array it
   takes, freed after the call, and `functions.TakeText` for an array MEOS answers, which frees
   each text, so `TText.Values()` answers `[]string` and `TextSetMake(values)` takes one. An array MEOS reads a NULL element of (`nullableElements`) is a `[]*string`, whose nil element is the NULL: `Jsonb.DeleteArray(keys)`.
   An array of values of a class is a slice of the class, whose pointers `functions.Pointers`
   gathers: a nil element is a NULL, refused with the error MobilityDB raises for one, `null array
   element not allowed in this context`. The function of an aggregate skips a nil value, as an
   aggregate skips a NULL row.
   A nil handle given as an argument is a NULL as well: MEOS answers its error for an argument it
   needs, and reads one whose NULL has a meaning (`shape.nullable`).
   A parameter the shape lists in `outParams` is an extra result of the flat wrapper, whatever
   its name (`geom_minimum_bounding_radius` writes `radius`, `index_result_id` reads `result`),
   save the length of an array or byte buffer the call answers, which sizes it, and the arrays the
   shape lists in `outputArrays`. A method answers those results after its own, so
   `Geometry.MinimumBoundingRadius()` answers the circle's centre and radius, and each array MEOS
   fills beside the one it answers is a slice after it (#filled_array), or they are the fields of
   the struct of the record the catalog states (`objectModel.records`): `TPoint.Coords()` answers
   the x, the y and the z coordinates and the timestamps in a `PointCoords`. An array flagging the absent elements of the
   answered one (`arrayShape.nulls`) makes them nil: `Raster.DumpValues()` answers a `[]*float64`,
   nil at a nodata pixel. A `bool` function
   answers its values and whether there are any, so `RTreeNNCursor.Next()` answers an id, a
   distance and `ok`, as `PCPoint.GetX()` answers one value and `ok`.
   `python3 tools/objectgen.py --report` names each function the object model assigns a class and
   the object layer leaves out, with its reason.

## Who releases a value

MEOS allocates every value it answers, and the Go collector cannot see that memory, so the object
layer owns it. `XFromPointer` makes a new owner of the pointer it is given, which releases it once no
value refers to it, and `Free()` releases it at once; each method keeps the values it hands MEOS
alive until MEOS returns (`runtime.KeepAlive`). A value read as another class shares its owner
through `Cast[T](v)`, never a second `FromPointer` of the same pointer, which would release it twice.

What the owner does is read from the catalog (MEOS-API's `parser/ownership.py`), as every binding
reads it:

- `release`: the releaser every function answering one value of a class's C type states. `meos_free`
  releases with `functions.MeosFree`; a named releaser (`rtree_free`, `sptree_free`, `skiplist_free`, a
  cursor's `close`) is the class's release. A class the catalog states no release of (`MeosArray`,
  `Pcschema`, `Raster`) is left unreleased.
- `params[].ownership` `freed` or `replaced`: the call frees the argument or its answer replaces it
  (`temporal_append_tinstant`'s `temp`), so after the call its owner gives it up (`giveUp`) and its
  `Pointer()` answers nil. A member taking the values of an array argument stays in the flat layer.
- `params[].ownership` `borrowed`: the answer reads the argument until it is released, so its owner
  holds the argument's (`keepAlive`): a cursor holds the tree it walks.
- `ownership` `borrowed` on a result: MEOS keeps it, so a member answering one as a class stays in
  the flat layer.

A method takes every argument of its MEOS function (`AppendTinstant` takes `expand`).

A value the generated package converts to and from a Go value is released by the wrapper that
converts it. A string MEOS takes as a `text *` is made by `cText`, which frees the C string it is made
from, and the text is freed once the call returns; a `text *` MEOS answers, alone, through an
out-parameter or as an element of an array, is copied and freed with the string made of it by
`goText`, since every function answering one states `ownership` `caller`; a `char *` MEOS answers is
freed once `C.GoString` has copied it, and a `const char *` it answers is its own.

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
