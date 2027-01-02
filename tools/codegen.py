#
# This MobilityDB code is provided under The PostgreSQL License.
# Copyright (c) 2020-2026, Université libre de Bruxelles and MobilityDB
# contributors
#
# Permission to use, copy, modify, and distribute this software and its
# documentation for any purpose, without fee, and without a written
# agreement is hereby granted, provided that the above copyright notice and
# this paragraph and the following two paragraphs appear in all copies.
#
# IN NO EVENT SHALL UNIVERSITE LIBRE DE BRUXELLES BE LIABLE TO ANY PARTY FOR
# DIRECT, INDIRECT, SPECIAL, INCIDENTAL, OR CONSEQUENTIAL DAMAGES, INCLUDING
# LOST PROFITS, ARISING OUT OF THE USE OF THIS SOFTWARE AND ITS DOCUMENTATION,
# EVEN IF UNIVERSITE LIBRE DE BRUXELLES HAS BEEN ADVISED OF THE POSSIBILITY
# OF SUCH DAMAGE.
#
# UNIVERSITE LIBRE DE BRUXELLES SPECIFICALLY DISCLAIMS ANY WARRANTIES,
# INCLUDING, BUT NOT LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY
# AND FITNESS FOR A PARTICULAR PURPOSE. THE SOFTWARE PROVIDED HEREUNDER IS ON
# AN "AS IS" BASIS, AND UNIVERSITE LIBRE DE BRUXELLES HAS NO OBLIGATIONS TO
# PROVIDE MAINTENANCE, SUPPORT, UPDATES, ENHANCEMENTS, OR MODIFICATIONS.
#

"""GoMEOS code generator.

Drives idiomatic Go wrapper generation from meos-idl.json (produced by the
MEOS-API parser).  Output is one Go source file per MEOS public header,
written to ``functions/`` and called by the object layer tools/objectgen.py
writes to ``types/``.  A function of a shape the generator does not handle is
a ``// TODO`` line naming the function and the shape.

Run from the repo root, as objectgen.py does before it writes ``types/``:

    python3 tools/codegen.py
"""

from __future__ import annotations

import json
import os
import re
import sys
from dataclasses import dataclass
from pathlib import Path

from license_banner import generated

# What opens each file of functions/
_OPENING = generated("tools/codegen.py")


def _family_enabled(entry: dict) -> bool:
    """Whether the family of a catalog entry is bound, as #familyEnabled of JMEOS
    ``FunctionsGenerator.java`` decides it: every family is, unless the environment
    names it OFF (``H3=OFF``), and the core always is."""
    family = entry.get("family")
    return not family or family == "CORE" or \
        os.environ.get(family, "").upper() not in ("OFF", "0", "FALSE")


def _include_of(entry: dict) -> str:
    """The path the catalog states an entry's header is included by, its ``include``,
    which #_include_of of MEOS-API ``parser/extractors.py`` writes: the header's path
    under the include directory of the installed headers the catalog is parsed from,
    ``pointcloud/pgsql_compat.h`` for one installed in a subdirectory, the name itself
    for one at the root. It reads one field of an entry as #_family_enabled reads its
    ``family``. A catalog without the field predates it and is refreshed
    (tools/refresh-from-master.sh)."""
    try:
        return entry["include"]
    except KeyError:
        sys.exit("tools/codegen.py: the catalog states no `include` for %s; refresh it "
                 "with tools/refresh-from-master.sh" % entry.get("name", entry.get("file")))


def _meos_first(header: str) -> tuple[bool, str]:
    """The order of the headers, meos.h first as the others build on its types, the
    key #header_files of PyMEOS-CFFI ``builder/build_pymeos.py`` sorts by."""
    return header != "meos.h", header


def header_plan(idl: dict) -> tuple[list[str], list[str]]:
    """``(groups, includes)``: the headers declaring a non-vendored catalog function of
    a bound family, one Go file each, by the catalog's ``file``; and the paths
    #declarations_header includes, the catalog's ``include`` (#_include_of) of the headers
    of the non-vendored functions, structures and enumerations. The catalog states both, so
    no prefix is listed. No sibling routine builds the lists; #generate reads them."""
    functions = [f for f in idl["functions"]
                 if not f.get("vendored") and _family_enabled(f)]
    entries = functions + [e for kind in ("structs", "enums")
                           for e in idl.get(kind, []) if not e.get("vendored")]
    paths = {e["file"]: _include_of(e) for e in entries}
    groups = {f["file"] for f in functions}
    return (sorted(groups, key=_meos_first),
            [paths[h] for h in sorted(paths, key=_meos_first)])


def _declared_type(slot: dict, spelled: str) -> str:
    """The C type a declaration gives a slot, as the header spells it: a slot of a type of
    its own over a width (``typedef``: ``Quadbin`` over ``uint64_t``) is declared by that
    name. gcc 14 drops the name of an anonymous enumeration (``MeosPixType``) from the type it
    composes of two spellings, and cgo then declares no parameter of it."""
    own = slot.get("typedef")
    return re.sub(r"\b(?!const\b)\w+", own, spelled, count=1) if own else spelled


def declarations_header(idl: dict, includes: list[str]) -> str:
    """``functions/meos_declarations.h``, which every cgo preamble includes, as MobilityDuck's
    #gen_meos_declarations writes its own: the headers of MEOS (#header_plan), for the types
    they define, every non-vendored function of a bound family declared from its catalog
    signature, and the names cgo reads the union operators by (#_union_alias_block). The name
    is parenthesized, ``(name)(...)``, which keeps a function-like macro of the same name from
    expanding over the declaration; a variadic function ends in ``...``."""
    out = ["/* The headers of MEOS, for the types they define, and every function GoMEOS binds,",
           " * declared from its signature in the catalog. */", "",
           "#ifndef GOMEOS_MEOS_DECLARATIONS_H", "#define GOMEOS_MEOS_DECLARATIONS_H", "",
           "#include <stddef.h>"]
    out += [f'#include "{h}"' for h in includes] + [""]
    for f in sorted(idl["functions"], key=lambda f: f["name"]):
        if f.get("vendored") or not _family_enabled(f):
            continue
        params = [_declared_type(p, p["cType"]) for p in f["params"]]
        params += ["..."] if f.get("variadic") else []
        ret = _declared_type(f["returnType"], f["returnType"]["c"])
        out.append(f'extern {ret} ({f["name"]})({", ".join(params) or "void"});')
    return "\n".join(out) + "\n" + _union_alias_block(idl) + "\n\n#endif\n"


# Forward-declared opaque types we never wrap (mirrors the cdef skip list
# the PyMEOS-CFFI builder applies).
OPAQUE_TYPES = ("json_object",)

# C-name skip list: functions handled by hand or intentionally hidden.
# CODEGEN-REGULAR-EXCEPTION: this is the documented audit bucket for the
# error-plumbing functions the binding never exposes (it drives errors through
# its own handler). meos_error joins it because it is the sole VARIADIC public
# MEOS function (``void meos_error(int, int, const char *, ...)``) and cgo
# cannot call a C variadic function at all -- it is unwrappable by construction,
# not skipped to pad coverage. Every other catalog function is emitted.
SKIPPED_FUNCTIONS = {
    "py_error_handler",
    "meos_initialize_error_handler",
    "meos_error",
    # The errno accessors are the plumbing this generator's own error
    # projection is built on: every emitted wrapper clears the errno before
    # its call and reads it after.  Wrapping them as ordinary functions would
    # both expose that plumbing as public API and be self-defeating -- a
    # generated MeosErrno() would reset the errno immediately before reading
    # it, and so always report success.  Callers get errors as Go errors.
    "meos_errno",
    "meos_errno_set",
    "meos_errno_restore",
    "meos_errno_reset",
}

# The error projection ------------------------------------------------------
#
# MEOS reports a failure out of band: the failing call sets a thread-local
# errno and returns a sentinel that is the maximum of its own return type.
# That sentinel can never answer the question by itself -- INT_MAX is a
# legitimate count, DBL_MAX a legitimate distance, and a bool has no spare
# value at all, so its failure is indistinguishable from a definite false.
# The out-of-band state is the only discriminator.
#
# Go's idiom for that channel is the trailing error result, so every emitted
# wrapper returns one.  This is applied to 100% of the emitted surface with no
# per-function exception: a rule that held for only some functions would need
# a hand-maintained list, and the property would stop being checkable.
#
# That state belongs to the operating-system thread, and Go may move a goroutine to
# another thread between two cgo calls.  So a wrapper holds its thread from the
# reset to its return: the reset, the call and the read are of one thread.
_ERRNO_RESET = "\tbeginCall()\n\tdefer endCall()"
_ERRNO_GUARD = "\tif _err = meosError(); _err != nil {\n\t\treturn\n\t}"


def _free_returned_string(return_c: str) -> str:
    """The free for a C string MEOS hands to the caller, or nothing.

    A ``char *`` result belongs to the caller: MEOS's own example frees it
    (``meos/examples/03_berlinmod_assemble.c`` does ``free(trip_str)`` on the
    result of ``temporal_as_hexwkb``).  ``C.GoString`` copies into Go memory, so
    without this the C allocation is unreachable the moment the wrapper returns.

    ``const char *`` is the opposite case and must NOT be freed: MEOS hands back
    a name it owns (``temporal_interp``, ``temporal_subtype``,
    ``temporal_basetype_name``).  The C declaration is the whole discriminator,
    so nothing here is inferred from a function's name or group.

    The free is deferred, so it runs after ``C.GoString`` has copied, and it sits
    after the errno guard so a failed call -- which returns no buffer -- never
    reaches it.
    """
    return "\n\tdefer C.meos_free(unsafe.Pointer(_cret))" if return_c == "char *" else ""


def _result_signature(all_returns: list[str]) -> str:
    """Render the Go result list, with the projected error appended.

    The results are named so the error guard can return the zero value of
    every result with a bare ``return``, which keeps the emitted guard one
    shape for every function rather than a per-type zero-value expression.
    """
    named = [f"_r{i} {go_type}" for i, go_type in enumerate(all_returns)]
    named.append("_err error")
    return f" ({', '.join(named)})"


@dataclass
class Signature:
    """The Go signature this generator emits for one MEOS function.

    A caller of a generated wrapper needs the shape the generator CHOSE, which is not
    the C parameter list: an out-parameter is folded into an extra result, an array and
    its length collapse into one slice, and a ``char *`` becomes a ``string``.  Reading
    the C signature instead reconstructs a shape the wrapper does not have.
    """

    c_name: str
    go_name: str
    params: list[tuple[str, str]]   # (Go parameter name, Go type), in order
    returns: list[str]              # Go result types, WITHOUT the trailing error


# Every wrapper this generator emits, by MEOS C name.  ``objectgen.py`` reads it so the
# object layer and the flat layer cannot disagree about a folded out-parameter: the
# object layer never parses a C parameter list, and a function absent from here has no
# wrapper to call.  Filled as each function is emitted, so a caller that emits one
# function gets that one entry and a full ``generate()`` run gets them all.
SIGNATURES: dict[str, Signature] = {}


def _record(c_name: str, go_name: str, go_args: list[str],
            returns: list[str]) -> None:
    """Record the signature just assembled, splitting each ``"name type"`` apart."""
    params = []
    for arg in go_args:
        name, _, go_type = arg.partition(" ")
        params.append((name, go_type))
    SIGNATURES[c_name] = Signature(c_name, go_name, params, list(returns))


# Type mapping ----------------------------------------------------------

@dataclass
class TypeMapping:
    go_type: str           # Go-side parameter / return type
    c_cast: str | None     # ``C.<cast>(x)`` template, ``{}`` is the Go expr
    from_c: str | None     # Convert a C result to Go (``{}`` is the C expr)


# The C types a slot's ``canonical`` spells, each with the Go type it crosses cgo as.
# A catalog slot states its width as MEOS declares it -- ``int32``, ``float8`` and
# ``Numeric`` reach this table as ``int32_t``, ``double`` and ``struct NumericData *``
# -- so this table is keyed on the C standard spellings and on nothing else.  The
# names the catalog KEEPS (``TimestampTz``, ``DateADT``, ``Oid``, ...), the callbacks
# and the enums are not rows written here: ``configure()`` derives one row for each
# from the catalog's own ``typedefs``, ``callbacks`` and ``enums``.  Pointer types map
# to the package's wrapper structs (``*STBox``, ``*Geom``, etc.) where the wrapper
# exposes an ``Inner()`` method returning the C pointer.
TYPE_MAP: dict[str, TypeMapping] = {
    "void":              TypeMapping("",         None,                                None),
    "bool":              TypeMapping("bool",     "C.bool({})",                        "bool({})"),
    "char":              TypeMapping("byte",     "C.char({})",                        "byte({})"),
    "int":               TypeMapping("int",      "C.int({})",                         "int({})"),
    "unsigned int":      TypeMapping("uint32",   "C.uint({})",                        "uint32({})"),
    "int8_t":            TypeMapping("int8",     "C.int8_t({})",                      "int8({})"),
    "int16_t":           TypeMapping("int16",    "C.int16_t({})",                     "int16({})"),
    "int32_t":           TypeMapping("int32",    "C.int32_t({})",                     "int32({})"),
    "int64_t":           TypeMapping("int64",    "C.int64_t({})",                     "int64({})"),
    "uint8_t":           TypeMapping("uint8",    "C.uint8_t({})",                     "uint8({})"),
    "uint16_t":          TypeMapping("uint16",   "C.uint16_t({})",                    "uint16({})"),
    "uint32_t":          TypeMapping("uint32",   "C.uint32_t({})",                    "uint32({})"),
    "uint64_t":          TypeMapping("uint64",   "C.uint64_t({})",                    "uint64({})"),
    "float":             TypeMapping("float32",  "C.float({})",                       "float32({})"),
    "double":            TypeMapping("float64",  "C.double({})",                      "float64({})"),
    "size_t":            TypeMapping("uint",     "C.size_t({})",                      "uint({})"),
    "uintptr_t":         TypeMapping("uintptr",  "C.uintptr_t({})",                   "uintptr({})"),
    # Opaque pointer family.  Every binding that consumes meos-idl.json
    # (PyMEOS-CFFI as `_ffi.CData`, MEOS.NET as `IntPtr`, meos-rs as
    # `*mut c_void`) surfaces these as raw pointers and lets the caller
    # supply a value obtained elsewhere (typically another wrapped
    # function's return).  GoMEOS follows the same convention.
    "void *":                  TypeMapping("unsafe.Pointer", "unsafe.Pointer({})",  "unsafe.Pointer({})"),
    "const void *":            TypeMapping("unsafe.Pointer", "unsafe.Pointer({})",  "unsafe.Pointer({})"),
    # cgo types ``void **`` as ``*unsafe.Pointer``; the Go side is an opaque
    # unsafe.Pointer cast to that at the call.
    "void **":                 TypeMapping("unsafe.Pointer", "(*unsafe.Pointer)(unsafe.Pointer({}))",  "unsafe.Pointer({})"),
    "const void **":           TypeMapping("unsafe.Pointer", "(*unsafe.Pointer)(unsafe.Pointer({}))",  "unsafe.Pointer({})"),
    # NO ENUM, CALLBACK OR KEPT-NAME ROW IS WRITTEN HERE: ``configure()`` derives one
    # per catalog entry, so a type MEOS adds is mapped the day it lands and one it
    # retires stops being mapped.
    "char *":            TypeMapping("string",   "C.CString({})",                     "C.GoString({})"),
    "const char *":      TypeMapping("string",   "C.CString({})",                     "C.GoString({})"),
    # PostgreSQL ``text`` is a varlena envelope around a Go string. MEOS
    # exposes the canonical converters ``cstring_to_text`` / ``text_to_cstring``
    # (public, exported, in the catalog): a Go string becomes ``cText(s)`` in,
    # which frees the C string it is made from, and ``goText(t)`` out, which frees
    # the text MEOS answers and the string made of it (cgo.go).  The catalog keeps
    # the name ``text`` and defines it as ``struct varlena``; the binding answers
    # the kept name with a string rather than the envelope.
    "text *":            TypeMapping("string",   "cText({})",  "goText({})"),
    "const text *":      TypeMapping("string",   "cText({})",  "goText({})"),
}

# Opaque MEOS struct pointers mapped to GoMEOS wrapper types.  When the
# pointer is an input, the caller passes the wrapper and the codegen emits
# ``.Inner()``.  When it is a return, the codegen wraps the pointer in a new
# instance.  ``Temporal`` is the interface type and uses ``CreateTemporal``.
WRAPPER_TYPES: dict[str, tuple[str, str]] = {
    # C struct name (without trailing space/star) -> (Go wrapper type, ctor expr).
    # The ctor expr uses a literal ``$res`` placeholder for the C result so we
    # do not collide with Python ``str.format`` parsing the embedded braces of
    # Go composite literals.
    # Every MEOS struct is a uniform opaque pointer handle (the meos-rs /
    # JMEOS pattern: the generated FFI never builds an OO interface or a
    # runtime subtype dispatch -- that idiomatic layer is retired). A
    # Temporal* return is just a *Temporal handle; the caller passes it back
    # to another MEOS call via Inner().
    "Temporal":          ("*Temporal",         "&Temporal{_inner: $res}"),
    "TInstant":          ("*TInstant",         "&TInstant{_inner: $res}"),
    "TSequence":         ("*TSequence",        "&TSequence{_inner: $res}"),
    "TSequenceSet":      ("*TSequenceSet",     "&TSequenceSet{_inner: $res}"),
    "STBox":             ("*STBox",            "&STBox{_inner: $res}"),
    "TBox":              ("*TBox",             "&TBox{_inner: $res}"),
    "Span":              ("*Span",             "&Span{_inner: $res}"),
    "SpanSet":           ("*SpanSet",          "&SpanSet{_inner: $res}"),
    "Set":               ("*Set",              "&Set{_inner: $res}"),
    "GSERIALIZED":       ("*Geom",             "&Geom{_inner: $res}"),
    "Interval":          ("*Interval",         "&Interval{_inner: $res}"),
    "Npoint":            ("*Npoint",           "&Npoint{_inner: $res}"),
    "Nsegment":          ("*Nsegment",         "&Nsegment{_inner: $res}"),
    "Cbuffer":           ("*Cbuffer",          "&Cbuffer{_inner: $res}"),
    "Pose":              ("*Pose",             "&Pose{_inner: $res}"),
    "Rgeo":              ("*Rgeo",             "&Rgeo{_inner: $res}"),
    "Jsonb":             ("*Jsonb",            "&Jsonb{_inner: $res}"),
    "JsonPath":          ("*JsonPath",         "&JsonPath{_inner: $res}"),
    "Pcpoint":           ("*Pcpoint",          "&Pcpoint{_inner: $res}"),
    "Pcpatch":           ("*Pcpatch",          "&Pcpatch{_inner: $res}"),
    "TPCBox":            ("*TPCBox",           "&TPCBox{_inner: $res}"),
    "MeosArray":         ("*MeosArray",        "&MeosArray{_inner: $res}"),
    "PCSCHEMA":          ("*PCSchema",         "&PCSchema{_inner: $res}"),
    "SkipList":          ("*SkipList",         "&SkipList{_inner: $res}"),
    "RTree":             ("*RTree",            "&RTree{_inner: $res}"),
    "Match":             ("*Match",            "&Match{_inner: $res}"),
    "BOX3D":             ("*Box3D",            "&Box3D{_inner: $res}"),
    "GBOX":              ("*GBox",             "&GBox{_inner: $res}"),
    "AFFINE":            ("*AFFINE",           "&AFFINE{_inner: $res}"),
    # PROJ declares PJ_CONTEXT as ``struct pj_ctx``, the structure the catalog's
    # canonical names, so the handle is keyed on the tag as cgo reads it.
    "struct_pj_ctx":     ("*PJContext",        "&PJContext{_inner: $res}"),
}


def enum_go_name(c_name: str) -> str:
    """The Go name of a catalog enum: the catalog's own name with the one change Go
    requires of an exported name, its first letter in upper case (`interpType`
    reads `InterpType`, `MeosType` stays). Its members keep the catalog's names
    (`INTERP_NONE`), which C already makes unique across every enum, as JMEOS,
    PyMEOS-CFFI and MEOS.NET name them. It sits beside #_go_name, which spells a
    function, whose snake_case C name Go must re-case whole; an enum's name is
    already a type name and needs only the capital."""
    return c_name[:1].upper() + c_name[1:]

# The catalog's enums, filled in by ``configure``. An enum crosses cgo as its own
# Go type, and taking the SET from the catalog is what keeps an enum MEOS adds
# from arriving unmapped the way a hand list leaves it -- the shape MEOS.NET's
# tools/codegen.py states at its own ENUM_TYPES.
ENUM_TYPES: set[str] = set()

# The rows written above, which ``configure`` restores before deriving the
# catalog's own, so a second run over another catalog keeps none of the first's.
_WRITTEN_TYPE_MAP = dict(TYPE_MAP)

# The catalog's structures, keyed on name, filled in by ``configure``: a pointer to
# one is an opaque handle, whether or not WRAPPER_TYPES gives it a typed one.
STRUCT_NAMES: set[str] = set()

# The names a slot's ``typedef`` gives a type of its own over a width (``H3Index``,
# ``Quadbin``, ``S2CellId``), each with the Go type of that width, filled in by
# ``configure``.  ``emit_types`` declares each as a Go alias of its width, so a
# signature names the type the catalog names while a caller still passes the width.
TYPEDEF_ALIASES: dict[str, str] = {}

# Every slot whose type ``slot_type`` cannot map, as ``(function, slot, canonical)``.
# ``generate`` stops on a non-empty list rather than emit any wrapper for it.
UNMAPPED: list[tuple[str, str, str]] = []


def configure(idl: dict) -> None:
    """Take from the catalog the type facts the mapping above reads.

    A HAND LIST GOES SHORT AND ALSO GOES STALE, in both directions at once, so no
    row naming a catalog type is written by hand.  Each enum crosses cgo as a Go
    type of its own, under ``enum_go_name``, so this and ``emit_types`` cannot
    disagree about a name.  Each callback is a C function pointer, which cgo represents
    uniformly as ``*[0]byte``: the Go side is an opaque unsafe.Pointer cast to it
    at the call, as JMEOS surfaces it as an opaque Pointer.  Each name the
    catalog keeps (``typedefs``: ``TimestampTz`` is ``int64_t``, ``Oid`` is
    ``unsigned int``) crosses as the Go type of the width it is defined as and is
    cast to its own C name, which the header declares; one defined as a
    structure is a structure.  Each name a slot's ``typedef`` gives a width
    crosses as that name, a Go alias of the width.
    """
    TYPE_MAP.clear()
    TYPE_MAP.update(_WRITTEN_TYPE_MAP)
    STRUCT_NAMES.clear()
    TYPEDEF_ALIASES.clear()
    UNMAPPED.clear()
    ENUM_TYPES.clear()
    ENUM_TYPES.update(e["name"] for e in idl.get("enums", []) if e.get("name"))
    for c_name in ENUM_TYPES:
        go_name = enum_go_name(c_name)
        TYPE_MAP[c_name] = TypeMapping(
            go_name, f"C.{c_name}({{}})", f"{go_name}({{}})")
    for cb in idl.get("callbacks", []):
        TYPE_MAP[cb["name"]] = TypeMapping(
            "unsafe.Pointer", "(*[0]byte)({})", "unsafe.Pointer({})")
    STRUCT_NAMES.update(s["name"] for s in idl.get("structs", []) if s.get("name"))
    for td in idl.get("typedefs", []):
        name, definition = td["name"], td["canonical"]
        if definition.startswith("struct "):
            STRUCT_NAMES.add(name)
            continue
        width = TYPE_MAP.get(definition)
        if width is not None and name not in TYPE_MAP:
            TYPE_MAP[name] = TypeMapping(width.go_type, f"C.{name}({{}})", width.from_c)
    for f in idl.get("functions", []):
        for slot in [f["returnType"], *f["params"]]:
            name = slot.get("typedef")
            if not name or name in TYPE_MAP:
                continue
            base, _ = _strip_qualifiers(slot["canonical"])
            width = TYPE_MAP.get(base)
            if width is None:
                continue  # left to slot_type, which names it when it is emitted
            TYPEDEF_ALIASES[name] = width.go_type
            TYPE_MAP[name] = TypeMapping(name, f"C.{name}({{}})", f"{name}({{}})")


def slot_type(slot: dict, function: str) -> str | None:
    """The C type a catalog slot is mapped from, spelled for the tables above.

    It is the slot's ``canonical``, the type as MEOS declares it, with the name a
    slot's ``typedef`` gives its width in place of the width.  A structure is
    spelled by the name WRAPPER_TYPES keys its handle on, and otherwise by its
    tag as cgo reads it (``struct_NumericData``), since no other name for it is
    stated.  A C function pointer type (``int (*)(void *, void *)``) is spelled
    as it stands.  A name that is no C type of the tables, catalog structure, enum,
    callback or typedef is recorded in UNMAPPED and answers None: no wrapper is
    emitted for a type the generator cannot map.
    """
    canonical = slot["canonical"]
    if _is_function_pointer(canonical):
        return canonical
    const = canonical.startswith("const ")
    base, stars = _strip_qualifiers(canonical)
    if base.startswith("struct "):
        tag = base[len("struct "):]
        if tag in WRAPPER_TYPES:
            base = tag
        elif tag in STRUCT_NAMES or "struct_" + tag in WRAPPER_TYPES:
            base = "struct_" + tag
        else:
            base = None
    elif slot.get("typedef"):
        base = slot["typedef"] if slot["typedef"] in TYPE_MAP else None
    elif base not in TYPE_MAP and base not in STRUCT_NAMES and base not in WRAPPER_TYPES:
        base = None
    if base is None:
        UNMAPPED.append((function, slot.get("name", "<return>"), canonical))
        return None
    return ("const " if const else "") + base + (" " + "*" * stars if stars else "")


def _is_function_pointer(c_type: str) -> bool:
    """Whether a C type is a function pointer stated in full, ``R (*)(A, ...)``."""
    return "(*)" in c_type


def _resolved(entry: dict) -> dict | None:
    """A copy of a catalog function whose slots carry the type ``slot_type`` maps
    them from, in the ``c`` / ``cType`` field the emitters read; None when a slot
    has a type the generator cannot map."""
    ret = slot_type(entry["returnType"], entry["name"])
    params = [dict(p, cType=slot_type(p, entry["name"])) for p in entry["params"]]
    if ret is None or any(p["cType"] is None for p in params):
        return None
    return dict(entry, returnType=dict(entry["returnType"], c=ret), params=params)


def emit_types(idl: dict, corpus: str) -> str:
    """Emit the type layer the flat wrappers depend on, under the preamble every
    generated file opens with: one opaque handle
    struct per MEOS wrapper type and one Go type + const block per catalog
    enum.  This is the meos-rs / JMEOS opaque-handle pattern (no OO interface,
    no runtime subtype dispatch) expressed in Go: every MEOS struct is a
    ``*C.<T>`` behind an ``Inner()`` accessor, and the caller only ever passes
    the handle back to another MEOS call.

    ``corpus`` is the full body of the emitted wrappers.  A wrapper type or
    enum is emitted ONLY if it is referenced there -- so a WRAPPER_TYPES entry
    no live function uses (no matching ``*C.<T>`` exists) and an enum whose
    family header is out of scope (e.g. the raster ``MeosPixType``) are dropped
    rather than declaring a Go alias to a C type cgo cannot see."""
    def referenced(go_name: str) -> bool:
        return re.search(rf"\b{re.escape(go_name)}\b", corpus) is not None

    out: list[str] = []

    # -- opaque wrapper structs (one per distinct referenced wrapper type) ---
    out.append("// -------------------- opaque handle types --------------------")
    seen: set[str] = set()
    for c_name, (go_type, _ctor) in WRAPPER_TYPES.items():
        go_name = go_type.lstrip("*")
        if go_name in seen or not referenced(go_name):
            continue
        # A blank line on each side of a type, the first under the section's comment, as
        # gofmt separates a type from the methods around it.
        out.append(("\n" if seen else "") + f"type {go_name} struct{{ _inner *C.{c_name} }}\n")
        seen.add(go_name)
        # Each method in the form gofmt writes it, a statement to a line.
        out.append(
            f"func (x *{go_name}) Inner() *C.{c_name} {{\n"
            f"\tif x == nil {{\n\t\treturn nil\n\t}}\n\treturn x._inner\n}}"
        )
        # A cgo type belongs to the package that declares it, so this package's
        # `*C.{c_name}` and a caller's own `*C.{c_name}` are DIFFERENT Go types
        # and Inner() cannot cross a package boundary. The handle is an opaque
        # MEOS pointer either way, so the pointer itself is the boundary -- the
        # same contract MEOS.NET's generated handles carry as IntPtr. A nil
        # handle yields a nil pointer and a nil pointer yields a nil handle, so
        # a MEOS entry answering NULL cannot become a dereference here.
        out.append(
            f"func (x *{go_name}) Pointer() unsafe.Pointer {{\n"
            f"\tif x == nil {{\n\t\treturn nil\n\t}}\n\treturn unsafe.Pointer(x._inner)\n}}"
        )
        out.append(
            f"func {go_name}FromPointer(p unsafe.Pointer) *{go_name} {{\n"
            f"\tif p == nil {{\n\t\treturn nil\n\t}}\n"
            f"\treturn &{go_name}{{_inner: (*C.{c_name})(p)}}\n}}"
        )

    # -- enums: Go type aliased to the C enum + a numeric const block --------
    out.append("\n// -------------------- enums --------------------")
    first_enum = True
    for e in idl.get("enums", []):
        c_name = e["name"]
        go_name = enum_go_name(c_name)
        if not referenced(go_name):
            continue
        # As gofmt writes them: a blank line between two declarations, the first under
        # the section's comment, and the constants' names padded to one column.
        out.append(("" if first_enum else "\n") + f"type {go_name} C.{c_name}")
        first_enum = False
        values = e.get("values", [])
        if values:
            names = [v["name"] for v in values]
            width = max(len(n) for n in names)
            out.append("\nconst (")
            for n, v in zip(names, values):
                out.append(f"\t{n.ljust(width)} {go_name} = {int(v['value'])}")
            out.append(")")

    # -- the names a slot's typedef gives a width, each an alias of it -----
    aliases = [f"type {name} = {go_type}"
               for name, go_type in sorted(TYPEDEF_ALIASES.items()) if referenced(name)]
    if aliases:
        out.append("\n// -------------------- named widths --------------------")
        out.extend(aliases)

    return _PER_HEADER_PREAMBLE + "\n".join(out) + "\n"


def _references_opaque(entry: dict) -> bool:
    if any(t in entry["returnType"]["canonical"] for t in OPAQUE_TYPES):
        return True
    return any(any(t in p["canonical"] for t in OPAQUE_TYPES) for p in entry["params"])


def _strip_qualifiers(c_type: str) -> tuple[str, int]:
    """Return ``(base_type, pointer_level)`` stripped of ``const`` and ``*``."""
    s = c_type.replace("const ", "").strip()
    stars = s.count("*")
    return s.replace("*", "").strip(), stars


def _go_type_for(c_type: str) -> tuple[str | None, str | None, str | None]:
    """Look up a C type in the mapping tables.

    Returns ``(go_type, c_cast, from_c)``; any field may be ``None`` when the
    type is not yet handled.
    """
    if _is_function_pointer(c_type):
        # cgo represents every C function pointer uniformly as ``*[0]byte``, so the
        # Go side is an opaque unsafe.Pointer cast to it at the call, as a callback
        # the catalog names is (#configure).
        return "unsafe.Pointer", "(*[0]byte)($x)", "unsafe.Pointer($x)"
    if c_type in TYPE_MAP:
        m = TYPE_MAP[c_type]
        # Normalise scalar/string templates to the same ``$x`` placeholder
        # the wrapper-type entries use, so emit_function only deals with one
        # substitution dialect.
        c_cast = m.c_cast.replace("{}", "$x") if m.c_cast else None
        from_c = m.from_c.replace("{}", "$x") if m.from_c else None
        return m.go_type, c_cast, from_c
    base, stars = _strip_qualifiers(c_type)
    if stars == 1 and base in WRAPPER_TYPES:
        go_type, ctor = WRAPPER_TYPES[base]
        # Pass through the wrapper as an input; convert back as a return.
        # The nil-safe Inner() hands a nil handle over as NULL, which MEOS refuses with its
        # own error, or reads where the argument has a meaning without a value.
        c_cast = "$x.Inner()"
        return go_type, c_cast, ctor.replace("$res", "$x")
    # JMEOS-flat fallback: any remaining pointer (an array ``T **``, a scalar
    # out-pointer, a ``void *``) is an opaque handle -- JMEOS maps every such
    # pointer to a raw ``Pointer`` and never unpacks it (the array->collection
    # conversion is a separate layer).  cgo needs the concrete pointer type at
    # the boundary, so the Go side is ``unsafe.Pointer`` and the call casts to
    # the exact C pointer type.
    if stars >= 1:
        if base == "void":
            # cgo maps ``void *`` -> unsafe.Pointer, ``void **`` ->
            # *unsafe.Pointer, etc.  A bare ``void *`` needs no cast.
            if stars == 1:
                return "unsafe.Pointer", "unsafe.Pointer($x)", "unsafe.Pointer($x)"
            cgotype = "*" * (stars - 1) + "unsafe.Pointer"
            return "unsafe.Pointer", f"({cgotype})(unsafe.Pointer($x))", "unsafe.Pointer($x)"
        cgotype = "*" * stars + f"C.{base}"
        return "unsafe.Pointer", f"({cgotype})(unsafe.Pointer($x))", "unsafe.Pointer($x)"
    return None, None, None


# Name conversion -------------------------------------------------------

def _go_name(c_name: str) -> str:
    """Convert ``snake_case`` to ``PascalCase`` while keeping initialisms."""
    parts = c_name.split("_")
    out = []
    for p in parts:
        if not p:
            continue
        # Preserve common acronyms in upper case for readability.
        if p.upper() in {"WKB", "WKT", "MFJSON", "JSON", "SRID", "EWKT", "EWKB",
                         "STBOX", "TBOX", "ID", "X", "Y", "Z", "T", "MFJ"}:
            out.append(p.upper())
        else:
            out.append(p[:1].upper() + p[1:])
    return "".join(out) or c_name


_GO_RESERVED = {"type", "func", "interface", "select", "case", "chan", "goto",
                "package", "import", "go", "defer", "return", "range", "var",
                "const", "for", "if", "else", "switch", "break", "continue",
                "default", "fallthrough", "map", "struct", "string"}


def _go_param_name(c_name: str) -> str:
    if c_name in _GO_RESERVED:
        return c_name + "_"
    return c_name


def _c_callee(c_name: str) -> str:
    """The identifier used at the ``C.<name>`` call site.

    cgo parses ``C.union_x`` as the C ``union x`` TYPE, not the function
    ``union_x`` -- so every MEOS ``union_*`` set/span operator is reached
    through a ``#define g<name> <name>`` alias #declarations_header writes
    (see ``_union_alias_block``), mirroring the hand-written cast.h ``gunion_``
    macros."""
    if c_name.startswith("union_"):
        return "g" + c_name
    return c_name


def _union_alias_block(idl: dict) -> str:
    names = sorted(f["name"] for f in idl["functions"]
                   if f["name"].startswith("union_"))
    if not names:
        return ""
    defines = "\n".join(f"#define g{n} {n}" for n in names)
    return ("\n/* cgo reads C.union_* as a union TYPE; alias the union "
            "operators so C.g<name> resolves them as functions. */\n" + defines)


# Parameter classification ---------------------------------------------

def _classify_param(p: dict, outs: set[str]) -> str:
    """Return ``OUTPUT_SCALAR`` for a parameter MEOS writes and ``INPUT`` otherwise.

    A parameter is an out-parameter when the catalog's ``shape.outParams`` lists it,
    as MEOS.NET's and JMEOS's generators read it: MEOS writes through it and the
    wrapper allocates it and answers it as an extra result.  Its name says nothing:
    ``geom_minimum_bounding_radius`` writes ``radius`` and ``index_result_id`` reads
    ``result``.  A ``void *`` is never a typed output that can be allocated, and
    every other parameter -- array pointers ``T **`` and their ``count`` companions
    included -- is a flat opaque INPUT, passed through as a handle for a higher
    layer to convert.  A pointer to a structure the public headers declare opaque,
    which the catalog spells by its tag (``struct MeosArray *``), is the value
    itself, made by MEOS and handed over for the call to fill, so it is an INPUT
    too, as #method_for of MEOS.NET's tools/objectgen.py reads it."""
    base, stars = _strip_qualifiers(p["cType"])
    if re.fullmatch(r"struct \w+ \*", p["canonical"]):
        return "INPUT"
    if stars >= 1 and p["name"] in outs and base != "void":
        return "OUTPUT_SCALAR"
    return "INPUT"


# Emission --------------------------------------------------------------

@dataclass
class EmittedFunc:
    name: str          # Go-side name
    code: str          # full Go source for the function
    skipped: bool      # true if emitted as a TODO stub


def _array_return_info(return_c: str):
    """Return ``(base_type, ptr_level)`` for ``T **`` / ``T *`` returns that
    pair with an OUTPUT_COUNT param, or ``None`` if the return is not an
    array shape."""
    base, stars = _strip_qualifiers(return_c)
    if stars in (1, 2):
        return base, stars
    return None


def _go_slice_elem(base: str, stars: int) -> tuple[str, str] | None:
    """For an array return ``base`` + ``stars``, return ``(elem_go_type,
    elem_ctor_template)`` where the template uses ``$x`` for the C element.

    The element type for a ``T **`` return is the wrapped pointer (``*Foo``);
    for a ``T *`` return of scalar elements it is the Go primitive."""
    if stars == 2 and base in WRAPPER_TYPES:
        go_type, ctor = WRAPPER_TYPES[base]
        return go_type, ctor.replace("$res", "$x")
    if stars == 2 and base == "char":
        # ``char **`` -> []string; each element is a C string.
        return "string", "C.GoString($x)"
    if stars == 2 and base == "text":
        # ``text **`` -> []string, each element read and freed by goText.
        return "string", "goText($x)"
    if stars == 1:
        scalar = TYPE_MAP.get(base)
        if scalar is not None:
            # Normalise the ``{}`` placeholder used inside TYPE_MAP to the
            # ``$x`` placeholder the emitter substitutes per element.
            ctor = (scalar.from_c or "$x").replace("{}", "$x")
            return scalar.go_type, ctor
        if base == "uint8_t":
            # ``uint8_t *`` byte buffer return -> []byte handled separately.
            return None
    return None


def counted_input(entry: dict) -> str | None:
    """The array ``entry`` takes whose length is that of the array it answers, one
    element for each of its values, as the shape states by the one ``lengthFrom`` of
    both (``geoarr_as_text(geoarr, count, maxdd)``); None otherwise."""
    shape = entry.get("shape") or {}
    length = (shape.get("arrayReturn") or {}).get("lengthFrom") or {}
    if length.get("kind") != "param":
        return None
    return next((a["param"] for a in shape.get("inputArrays") or []
                 if (a.get("lengthFrom") or {}).get("name") == length.get("name")), None)


def array_element(entry: dict) -> str | None:
    """The C type of the elements of the array ``entry`` answers, as its
    ``shape.arrayReturn`` states it, when MEOS writes the array's length through
    an ``int *`` out-parameter (``floatset_values(s, &count)``) or the length is that
    of an array the call takes (#counted_input); None otherwise."""
    shape = entry.get("shape") or {}
    array = shape.get("arrayReturn") or {}
    length = array.get("lengthFrom") or {}
    if length.get("kind") != "param":
        return None
    count = next((p for p in entry["params"] if p["name"] == length.get("name")), None)
    if count is None or (count["canonical"].replace(" ", "") != "int*"
                         and counted_input(entry) is None):
        return None
    return (array.get("element") or {}).get("canonical")


# The copy helper each element type of an emitted array return is read through,
# keyed by the element's C type stripped of const ("*" keys the one helper of every
# pointer element), with the Go type of the element it answers and the element's
# kind, "scalar", "pointer" or "struct":
# ``ARRAY_TAKERS["double"] == ("TakeDoubleArray", "float64", "scalar")``.
# #array_takers fills it from the catalog; tools/objectgen.py reads it.
ARRAY_TAKERS: dict[str, tuple[str, str, str]] = {}


BINDING = "GoMEOS"


def binding_version() -> str:
    """The Go source of the version pair of this binding under its own name, beside
    the version pair of the MEOS it links (`MeosVersion`, `MeosFullVersion`, generated
    from the catalog), as `binding_version` of MobilityDuck's tools/codegen_duck_udfs.py
    writes `mobilityduckVersion` and as #meos_errors writes the errors: from #BINDING
    come `GomeosVersion` and `GomeosFullVersion`, the binding's name with only its
    first letter in upper case as every exported Go name is, the text they answer
    (`GoMEOS <module version>`) and the module path, the one go.mod states, which the
    build information names the version under. tools/templates/version.go.tmpl holds
    the source, its names written @BINDING@, @Binding@, @binding@ and @MODULE@. A
    go.mod stating no module stops the run."""
    go_mod = (Path(__file__).resolve().parent.parent / "go.mod").read_text()
    module = next((line.split()[1] for line in go_mod.splitlines()
                   if line.startswith("module ")), None)
    if not module:
        raise SystemExit("codegen: go.mod states no module")
    lower = BINDING.lower()
    template = (Path(__file__).parent / "templates" / "version.go.tmpl").read_text()
    return (template.replace("@MODULE@", module).replace("@BINDING@", BINDING)
            .replace("@Binding@", lower.capitalize()).replace("@binding@", lower))


def meos_errors(idl: dict) -> str:
    """The Go source of the errors a MEOS call reports, from the catalog's error
    contract (`objectModel.errors`), written into cgo.go beside the helpers
    #array_takers writes, as the error types of MEOS.js and MEOS.NET are written
    from the same contract: the base the contract names (`MeosException`)
    carrying the code, one type per code under the code's `exception` name
    (`MeosInvalidArgException`), each unwrapping to the base so `errors.As`
    reaches either, and `newMeosException`, which answers the type of a code. A
    contract without its base or a code without its name stops the run."""
    errors = idl.get("objectModel", {}).get("errors", {})
    base = errors.get("base")
    codes = [c for c in errors.get("codes", []) if c.get("value")]
    if not base or not codes:
        raise SystemExit("codegen: the catalog states no error base or no error codes")
    out = [f"// {base} reports that the MEOS call behind a wrapper failed, carrying the",
           "// error code MEOS recorded for it. Each code has a type of its own under it.",
           f"type {base} struct {{", "\tCode int", "}", "",
           f"func (e *{base}) Error() string {{",
           '\treturn fmt.Sprintf("meos: error %d", e.Code)', "}"]
    for c in codes:
        name = c.get("exception")
        if not name:
            raise SystemExit(f"codegen: the catalog states no exception for {c['name']}")
        out += ["", f"// {name} reports {c['name']}: {c.get('meaning', '').rstrip('.')}.",
                f"type {name} struct {{", f"\t{base}", "}", "",
                f"func (e *{name}) Unwrap() error {{", f"\treturn &e.{base}", "}"]
    out += ["", "// newMeosException answers the error of the type of a MEOS error code.",
            "func newMeosException(code int) error {", "\tswitch code {"]
    for c in codes:
        out += [f"\tcase {int(c['value'])}:",
                f"\t\treturn &{c['exception']}{{{base}{{Code: code}}}}"]
    out += ["\t}", f"\treturn &{base}{{Code: code}}", "}", ""]
    return "\n".join(out)

_POINTER_TAKER = '''
// TakePointerArray copies the n pointers of the array a MEOS function answered at
// p into a Go slice and frees MEOS's array, as #TakeBytes copies a byte buffer; the
// values the pointers address are not copied. A nil array answers nil.
func TakePointerArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
\tif p == nil {
\t\treturn nil
\t}
\tdefer C.meos_free(p)
\treturn append([]unsafe.Pointer(nil), unsafe.Slice((*unsafe.Pointer)(p), int(n))...)
}
'''


def array_takers(idl: dict) -> str:
    """The Go source of the copy helper of each element type an emitted function
    answers an array of (#array_element), which fills ARRAY_TAKERS. A scalar
    element is read at the width of its C type and converted as TYPE_MAP converts
    a scalar result, so a C ``int`` array becomes a []int. A pointer element is
    answered as it stands. A structure element lies inside the array, which MEOS
    allocates as one block, so each is copied into a block of its own, which the
    pointer answered addresses and which outlives the array."""
    ARRAY_TAKERS.clear()
    out = []
    # The functions the object model names a class's copy (span_copy, stbox_copy).
    copies = {m["function"] for spec in ((idl.get("objectModel") or {}).get("classes") or {}).values()
              for m in spec.get("methods") or [] if m.get("ooName") == "copy"}
    for entry in sorted(idl.get("functions", []), key=lambda e: e["name"]):
        element = array_element(entry) if entry["name"] in SIGNATURES else None
        if element is None:
            continue
        base, stars = _strip_qualifiers(element)
        if stars == 1:
            key, taker, go_type, kind = "*", "TakePointerArray", "unsafe.Pointer", "pointer"
            if key not in ARRAY_TAKERS:
                out.append(_POINTER_TAKER)
        elif stars == 0 and (base in WRAPPER_TYPES or base in STRUCT_NAMES):
            cname = base.replace("struct ", "struct_")
            # named as the handle the flat layer declares for the structure is named
            # (`STBox`), else as #_go_name spells the C name
            named = WRAPPER_TYPES[base][0].lstrip("*") if base in WRAPPER_TYPES else _go_name(cname)
            key, taker, go_type, kind = base, f"Take{named}Array", "unsafe.Pointer", "struct"
            if key not in ARRAY_TAKERS:
                # A structure whose class the object model gives a copy (`span_copy`) is
                # copied by it, so that MEOS allocates the block and the class's release,
                # meos_free, frees it, whichever allocator meos_initialize_allocator
                # installed; any other is copied into a block of the C allocator, which
                # functions.Free frees.
                copy = next((f["name"] for f in idl.get("functions", [])
                             if f["name"] in copies and len(f.get("params") or []) == 1
                             and " ".join(f["params"][0]["canonical"].replace("struct ", "").split())
                             == f"const {base.replace('struct ', '')} *"), None)
                if copy:
                    fill = (f"\t\tout[i] = unsafe.Pointer(C.{copy}((*C.{cname})(unsafe.Add(p, "
                            f"uintptr(i)*uintptr(size)))))\n")
                    owner = f"MEOS allocates by {copy} and meos_free frees"
                else:
                    fill = (f"\t\tout[i] = C.malloc(size)\n"
                            f"\t\tC.memcpy(out[i], unsafe.Add(p, uintptr(i)*uintptr(size)), size)\n")
                    owner = "the C allocator allocates and Free frees"
                out.append(
                    f"\n// {taker} copies each of the n elements of C type {base} of the array\n"
                    f"// a MEOS function answered at p into a block of its own, which {owner},\n"
                    f"// the pointer answered addressing it, and frees MEOS's array, as #TakeBytes\n"
                    f"// copies a byte buffer. A nil array answers nil.\n"
                    f"func {taker}(p unsafe.Pointer, n int32) []unsafe.Pointer {{\n"
                    f"\tif p == nil {{\n\t\treturn nil\n\t}}\n"
                    f"\tdefer C.meos_free(p)\n"
                    f"\tsize := C.size_t(C.sizeof_{cname})\n"
                    f"\tout := make([]unsafe.Pointer, n)\n"
                    f"\tfor i := range out {{\n"
                    + fill +
                    f"\t}}\n"
                    f"\treturn out\n}}\n")
        elif stars == 0 and base in TYPE_MAP \
                and TYPE_MAP[base].go_type not in ("", "unsafe.Pointer"):
            key, taker, go_type, kind = base, f"Take{_go_name(base)}Array", TYPE_MAP[base].go_type, "scalar"
            if key not in ARRAY_TAKERS:
                convert = (TYPE_MAP[base].from_c or "{}").replace("{}", "e")
                out.append(
                    f"\n// {taker} copies the n elements of C type {base} of the array a MEOS\n"
                    f"// function answered at p into a Go slice and frees MEOS's array, as\n"
                    f"// #TakeBytes copies a byte buffer. A nil array answers nil.\n"
                    f"func {taker}(p unsafe.Pointer, n int32) []{go_type} {{\n"
                    f"\tif p == nil {{\n\t\treturn nil\n\t}}\n"
                    f"\tdefer C.meos_free(p)\n"
                    f"\telems := unsafe.Slice((*C.{base})(p), int(n))\n"
                    f"\tout := make([]{go_type}, len(elems))\n"
                    f"\tfor i, e := range elems {{\n\t\tout[i] = {convert}\n\t}}\n"
                    f"\treturn out\n}}\n")
        else:
            continue
        ARRAY_TAKERS[key] = (taker, go_type, kind)
    return "".join(out)


# The helper making the C array of each element type an emitted function takes an
# array of, keyed and valued as ARRAY_TAKERS is, by which #array_makers fills it.
ARRAY_MAKERS: dict[str, tuple[str, str, str]] = {}


def written_maker(struct: dict) -> str | None:
    """The Go structure standing for a catalog structure of scalars and strings no
    class wraps, and the helper making the C array of them a function reads in place
    (#array_makers), as #written_struct of MEOS.NET's tools/objectgen.py lays one out;
    or None when a field is anything else. A string is a copy the call frees, and one
    the catalog states MEOS accepts as NULL is a ``*string``."""
    name, declared, writes = struct["name"], [], []
    for f in struct.get("fields") or []:
        base, stars = _strip_qualifiers(f["canonical"])
        field, at = _go_name(f["name"]), f"out[i].{f['name']}"
        if base == "char" and stars == 1 and f.get("nullable"):
            declared.append((field, "*string"))
            writes.append(f"\t\tif e.{field} != nil {{\n\t\t\t{at} = text(*e.{field})\n\t\t}}\n")
        elif base == "char" and stars == 1:
            declared.append((field, "string"))
            writes.append(f"\t\t{at} = text(e.{field})\n")
        elif stars == 0 and base in TYPE_MAP and TYPE_MAP[base].go_type not in ("", "unsafe.Pointer"):
            declared.append((field, TYPE_MAP[base].go_type))
            writes.append(f"\t\t{at} = {(TYPE_MAP[base].c_cast or '{}').replace('{}', f'e.{field}')}\n")
        else:
            return None
    if not declared:
        return None
    # gofmt aligns the types of the fields
    wide = max(len(field) for field, _ in declared)
    return (
        f"\n// {name} is a value of the MEOS C structure {name}.\n"
        f"type {name} struct {{\n"
        + "".join(f"\t{field:<{wide}} {go}\n" for field, go in declared) + "}\n"
        f"\n// Make{name}Array answers the C array of the values a MEOS function reads in\n"
        f"// place, and the function freeing it and the copies of its strings once the call\n"
        f"// returns, MEOS copying what it keeps. No value answers a nil array.\n"
        f"func Make{name}Array(elems []{name}) (unsafe.Pointer, func()) {{\n"
        f"\tif len(elems) == 0 {{\n\t\treturn nil, func() {{}}\n\t}}\n"
        f"\tvar texts []unsafe.Pointer\n"
        f"\ttext := func(s string) *C.char {{\n"
        f"\t\tc := C.CString(s)\n\t\ttexts = append(texts, unsafe.Pointer(c))\n\t\treturn c\n\t}}\n"
        f"\tp := C.calloc(C.size_t(len(elems)), C.size_t(C.sizeof_{name}))\n"
        f"\tout := unsafe.Slice((*C.{name})(p), len(elems))\n"
        f"\tfor i, e := range elems {{\n" + "".join(writes) + "\t}\n"
        f"\treturn p, func() {{\n"
        f"\t\tfor _, t := range texts {{\n\t\t\tC.free(t)\n\t\t}}\n\t\tC.free(p)\n\t}}\n}}\n")


def array_makers(idl: dict) -> str:
    """The Go source of the helper making the C array of each element type an
    emitted function takes an array of (``shape.inputArrays``), which fills
    ARRAY_MAKERS, the counterpart of #array_takers. A scalar element is written at
    the width of its C type and a structure element is copied into the array."""
    ARRAY_MAKERS.clear()
    out = []
    structs = {s["name"]: s for s in idl.get("structs", []) if s.get("name")}
    for entry in sorted(idl.get("functions", []), key=lambda e: e["name"]):
        if entry["name"] not in SIGNATURES:
            continue
        # An array the call frees is one MEOS made, so no caller writes it
        freed = {p["name"] for p in entry["params"] if p.get("ownership") == "freed"}
        for a in (entry.get("shape") or {}).get("inputArrays") or []:
            base, stars = _strip_qualifiers((a.get("element") or {}).get("canonical") or "")
            if stars or base in ARRAY_MAKERS:
                continue
            if base in structs and base not in WRAPPER_TYPES:
                code = None if a["param"] in freed else written_maker(structs[base])
                if code:
                    ARRAY_MAKERS[base] = (f"Make{base}Array", base, "written")
                    out.append(code)
                continue
            if base in WRAPPER_TYPES:
                cname = base.replace("struct ", "struct_")
                named, go_type, kind = WRAPPER_TYPES[base][0].lstrip("*"), "unsafe.Pointer", "struct"
                fill = f"\t\tout[i] = *(*C.{cname})(e)\n"
            elif base in TYPE_MAP and TYPE_MAP[base].go_type not in ("", "unsafe.Pointer"):
                cname, named, go_type, kind = base, _go_name(base), TYPE_MAP[base].go_type, "scalar"
                fill = f"\t\tout[i] = {(TYPE_MAP[base].c_cast or '{}').replace('{}', 'e')}\n"
            else:
                continue
            maker = f"Make{named}Array"
            ARRAY_MAKERS[base] = (maker, go_type, kind)
            out.append(
                f"\n// {maker} answers the C array of the elements, of C type {base}, a MEOS\n"
                f"// function takes, and the function freeing it once the call returns, as\n"
                f"// #MakeTexts answers an array of texts. No element answers a nil array.\n"
                f"func {maker}(elems []{go_type}) (unsafe.Pointer, func()) {{\n"
                f"\tif len(elems) == 0 {{\n\t\treturn nil, func() {{}}\n\t}}\n"
                f"\tp := C.malloc(C.size_t(len(elems)) * C.size_t(C.sizeof_{cname}))\n"
                f"\tout := unsafe.Slice((*C.{cname})(p), len(elems))\n"
                f"\tfor i, e := range elems {{\n" + fill + "\t}\n"
                f"\treturn p, func() {{ C.free(p) }}\n}}\n")
    return "".join(out)


def _emit_array_input_group(entry: dict, group: dict) -> EmittedFunc:
    """Emit a wrapper for functions that take N parallel input arrays sharing
    one count parameter (e.g. ``tpointseq_make_coords``).  Each array param
    becomes a Go slice; nullable members accept ``nil`` for the empty case."""
    c_name = entry["name"]
    go_name = _go_name(c_name)
    return_c = entry["returnType"]["c"]
    params = entry["params"]
    array_params = set(group["params"])
    count_param = group["count"]
    nullable = set(group.get("nullable", []))

    ret_go, _, ret_from_c = _go_type_for(return_c)
    if ret_go is None and return_c != "void":
        return EmittedFunc(go_name, _todo_stub(c_name, "arrayInputGroup return shape " + return_c), True)

    go_args, inner_args, deferred = [], [], []
    primary = None
    for p in params:
        pname = _go_param_name(p["name"])
        ptype = p["cType"]
        base, stars = _strip_qualifiers(ptype)
        if p["name"] in array_params:
            primary = primary or pname
            go_t = TYPE_MAP[base].go_type if base in TYPE_MAP else None
            if go_t is None:
                return EmittedFunc(go_name, _todo_stub(c_name, "arrayInputGroup element " + base), True)
            go_args.append(f"{pname} []{go_t}")
            local = f"_c_{pname}"
            if p["name"] in nullable:
                deferred.append(f"var {local} []C.{base}")
                deferred.append(f"if {pname} != nil {{")
                deferred.append(f"\t{local} = make([]C.{base}, len({pname}))")
                if go_t == "int":
                    deferred.append("\t" + _narrow_each(local, base, pname, f"{go_name}({pname})")
                                    .replace("\n", "\n\t"))
                else:
                    deferred.append(f"\tfor _i, _v := range {pname} {{ {local}[_i] = C.{base}(_v) }}")
                deferred.append(f"}}")
                inner_args.append(f"_ptr_or_nil_{base}({local})")
            else:
                deferred.append(f"{local} := make([]C.{base}, len({pname}))")
                if go_t == "int":
                    deferred.append(_narrow_each(local, base, pname, f"{go_name}({pname})"))
                else:
                    deferred.append(f"for _i, _v := range {pname} {{ {local}[_i] = C.{base}(_v) }}")
                inner_args.append(f"&{local}[0]")
        elif p["name"] == count_param:
            base, _ = _strip_qualifiers(ptype)
            if base in _NARROW_C:
                n = _narrow(f"len({primary})", f"{go_name}(len({primary}))",
                            f"_n_{pname}", deferred, base)
                inner_args.append(f"C.{base}({n})")
            else:
                inner_args.append(f"C.{base}(len({primary}))")
        else:
            go_t, c_cast, _ = _go_type_for(ptype)
            if go_t is None:
                return EmittedFunc(go_name, _todo_stub(c_name, "arrayInputGroup other param " + ptype), True)
            go_args.append(f"{pname} {go_t}")
            if go_t == "int" and _strip_qualifiers(ptype)[0] in _NARROW_C:
                inner_args.append(c_cast.replace(
                    "$x", _narrow(pname, f"{go_name}({pname})", f"_n_{pname}", deferred,
                                  _strip_qualifiers(ptype)[0])))
            else:
                inner_args.append(c_cast.replace("$x", pname) if c_cast else pname)

    sig_args = ", ".join(go_args)
    call = f"C.{_c_callee(c_name)}({', '.join(inner_args)})"
    body = "\n".join("\t" + d for d in deferred)
    ret_sig = _result_signature([] if return_c == "void" else [ret_go])
    if return_c == "void":
        tail = f"{_ERRNO_RESET}\n\t{call}\n{_ERRNO_GUARD}\n\treturn"
    else:
        tail = (f"{_ERRNO_RESET}\n\t_cret := {call}\n{_ERRNO_GUARD}"
                f"{_free_returned_string(return_c)}\n"
                f"\treturn {ret_from_c.replace('$x', '_cret')}, nil")
    code = (
        f"// {go_name} wraps MEOS C function {c_name}.\n"
        f"func {go_name}({sig_args}){ret_sig} {{\n"
        f"{body}\n{tail}\n}}\n"
    )
    _record(c_name, go_name, go_args, [] if return_c == "void" else [ret_go])
    return EmittedFunc(go_name, code, False)


def _declared_type_names() -> set[str]:
    """The Go types #emit_types may declare: the handles, the enums and the aliases of
    a width."""
    return ({go_type.lstrip("*") for go_type, _ctor in WRAPPER_TYPES.values()}
            | {TYPE_MAP[e].go_type for e in ENUM_TYPES} | set(TYPEDEF_ALIASES))


def emit_function(entry: dict) -> EmittedFunc:
    c_name = entry["name"]
    go_name = _go_name(c_name)
    return_c = entry["returnType"]["c"]
    params = entry["params"]
    shape = entry.get("shape", {})

    # ``shape.skip`` (from meta/meos-meta.json) marks functions the codegen
    # is told to omit entirely (function-pointer args, void ** internals).
    if "skip" in shape:
        return EmittedFunc(go_name, _todo_stub(c_name, "skip: " + shape["skip"]), True)

    # A Go package declares a name once, so a wrapper named as a type the package
    # declares (``span_set`` is ``SpanSet``, the handle of ``SpanSet *``) is left out
    # with its reason, as objectgen.py defers an aggregate whose name is taken in the
    # package.
    if go_name in _declared_type_names():
        return EmittedFunc(go_name, _todo_stub(
            c_name, f"{go_name} is taken in the package by a type"), True)

    # Every slot is mapped from its catalog type; ``generate`` stops on one that
    # cannot be, so the code returned here is never written.
    entry = _resolved(entry)
    if entry is None:
        return EmittedFunc(go_name, "", True)
    return_c = entry["returnType"]["c"]
    params = entry["params"]

    nullable = set(shape.get("nullable", []))

    # ``shape.arrayInputGroup`` describes N parallel input arrays that share
    # one count.  We hand-roll a separate emission path for these because
    # the heuristic loop expects a single (array, count) pair.
    if "arrayInputGroup" in shape:
        return _emit_array_input_group(entry, shape["arrayInputGroup"])

    # ``shape.outputArrays`` declares parallel out-parameters sharing the
    # primary length.  Hold the metadata for the param walk to recognise
    # them and for the body-assembly pass to unpack them after the call.
    # JMEOS-flat: output arrays are passed through as opaque pointer params,
    # not unpacked into Go slices, so no declared-output-array set is used.
    declared_output_arrays: dict = {}

    # Pre-classify every parameter so the input loop can skip ones that
    # become outputs or array-length companions.
    # A ``char *`` return's ``size_t *`` the shape lists in ``outParams`` states the
    # size of the string the call answers, its terminator included: it leaves the
    # signature and the string is copied for that size (#takeString, freed as
    # #_free_returned_string frees it), as objectgen.py's #method_for reads a byte
    # buffer's length from the same shape.
    string_size_outs = set()
    if return_c.replace(" ", "") == "char*":
        string_size_outs = {
            p["name"] for p in params
            if p["name"] in (shape.get("outParams") or [])
            and p["cType"].replace(" ", "") == "size_t*"}

    # The out-parameters answered as extra results: those the shape lists in
    # ``outParams``, save the length of an array the call answers or fills and the
    # ``size_t *`` size of a byte buffer it answers, each of which sizes the array
    # or buffer it goes with (objectgen.py reads a buffer's as #method_for does),
    # and the arrays the shape lists in ``outputArrays``, which pass through as
    # handles.
    lengths = {(a.get("lengthFrom") or {}).get("name")
               for a in [shape.get("arrayReturn") or {}] + list(shape.get("outputArrays") or [])
               if (a.get("lengthFrom") or {}).get("kind") == "param"}
    if return_c.replace(" ", "").replace("const", "") == "uint8_t*":
        lengths |= {p["name"] for p in params if p["cType"].replace(" ", "") == "size_t*"}
    scalar_outs = (set(shape.get("outParams") or []) - lengths
                   - {a["param"] for a in shape.get("outputArrays") or []})

    def classify_one(p, i):
        if p["name"] in string_size_outs:
            return "STRING_SIZE"
        return _classify_param(p, scalar_outs)
    classes = [classify_one(p, i) for i, p in enumerate(params)]

    # Identify a paired array return.  Three shapes, in priority order:
    #  (m) shape.arrayReturn metadata -> length from sibling accessor
    #  (a) explicit OUTPUT_COUNT param -> slice length comes from C
    #  (b) an ARRAY_LENGTH input -> slice length matches the input slice
    has_out_count = "OUTPUT_COUNT" in classes
    has_in_length = "ARRAY_LENGTH" in classes
    is_array_return = False
    array_length_source: str | None = None  # ``c_count`` or ``len(input_slice)``
    array_elem_go = array_elem_ctor = None

    # JMEOS-flat: an array return is a raw opaque pointer, never a length-driven
    # Go slice, so the accessor-length metadata path stays disabled.
    array_meta = None
    if array_meta and array_meta.get("kind") == "accessor" and return_c != "void":
        info = _array_return_info(return_c)
        if info is not None:
            base, stars = info
            elem = _go_slice_elem(base, stars)
            if elem is None and stars == 2 and base == "text":
                # ``text **`` array returns lower to []string.
                elem = ("string", "goText($x)")
            if elem is not None:
                is_array_return = True
                array_elem_go, array_elem_ctor = elem
                accessor_func = array_meta["func"]
                accessor_arg = _go_param_name(array_meta["arg"])
                cast_to = array_meta.get("castTo")
                arg_expr = f"{accessor_arg}.Inner()" if cast_to else f"{accessor_arg}.Inner()"
                # When castTo is set, force the accessor's first param to that
                # type via cgo's unsafe.Pointer ladder.  Otherwise pass the
                # wrapper's Inner() directly.
                if cast_to:
                    cast_base = _strip_qualifiers(cast_to)[0]
                    arg_expr = f"(*C.{cast_base})(unsafe.Pointer({accessor_arg}.Inner()))"
                array_length_source = f"int(C.{accessor_func}({arg_expr}))"
    if (has_out_count or has_in_length) and return_c not in ("void",):
        info = _array_return_info(return_c)
        if info is not None:
            base, stars = info
            elem = _go_slice_elem(base, stars)
            if elem is not None:
                is_array_return = True
                array_elem_go, array_elem_ctor = elem
            elif stars == 1 and base == "uint8_t":
                # WKB-style ``uint8_t *`` paired with ``size_t *size_out``.
                is_array_return = True
                array_elem_go = "byte"
                array_elem_ctor = "byte($x)"
        if is_array_return and not has_out_count:
            # Length is taken from the input slice ``len(...)``; find the
            # first ARRAY_LENGTH index and read the preceding param name.
            length_idx = next(i for i, c in enumerate(classes) if c == "ARRAY_LENGTH")
            array_length_source = f"len({_go_param_name(params[length_idx - 1]['name'])})"

    # Resolve the return type when not an array shape.
    if is_array_return:
        ret_go = f"[]{array_elem_go}"
        ret_from_c = None
    else:
        ret_go, _, ret_from_c = _go_type_for(return_c)
        if ret_go is None and return_c != "void":
            return EmittedFunc(go_name, _todo_stub(c_name, "unsupported return type " + return_c), True)

    # Walk parameters, building Go-side signature args and C-side call args.
    go_args = []
    inner_args = []
    deferred = []
    extra_returns: list[tuple[str, str, str]] = []  # (go_type, var_name, c_to_go expr)
    array_length_for: list[int] = []  # indices of ARRAY_LENGTH params (skipped from sig)
    array_count_local: str | None = None  # the OUTPUT_COUNT local for array returns

    for i, p in enumerate(params):
        pname = _go_param_name(p["name"])
        ptype = p["cType"]
        cls = classes[i]

        if cls == "STRING_SIZE":
            deferred.append("var _size C.size_t")
            inner_args.append("&_size")
            continue

        if cls == "ARRAY_LENGTH":
            # Length is derived from the preceding slice's len(); locate it.
            prev_name = _go_param_name(params[i - 1]["name"])
            base, _ = _strip_qualifiers(ptype)
            if base in _NARROW_C:
                n = _narrow(f"len({prev_name})", f"{go_name}(len({prev_name}))",
                            f"_n_{pname}", deferred, base)
                inner_args.append(f"C.{base}({n})")
            else:
                inner_args.append(f"C.{base}(len({prev_name}))")
            array_length_for.append(i - 1)
            continue

        if cls == "OUTPUT_COUNT":
            base, _ = _strip_qualifiers(ptype)
            local = f"_out_{pname}"
            deferred.append(f"var {local} C.{base}")
            inner_args.append(f"&{local}")
            # If this count is paired with an array return, it is not
            # surfaced as a separate Go return -- it controls the slice
            # length.
            if is_array_return:
                array_count_local = local
            else:
                extra_returns.append(
                    ("int" if base == "int" else "uint", local,
                     f"int({local})" if base == "int" else f"uint({local})"))
            continue

        if cls == "OUTPUT_SCALAR":
            base, stars = _strip_qualifiers(ptype)
            # Wrapped opaque output (e.g. ``GSERIALIZED ** result``).
            if stars == 2 and base in WRAPPER_TYPES:
                go_type, ctor = WRAPPER_TYPES[base]
                local = f"_out_{pname}"
                deferred.append(f"var {local} *C.{base}")
                inner_args.append(f"&{local}")
                extra_returns.append((go_type, local, ctor.replace("$res", local)))
                continue
            # text** -> string
            if stars == 2 and base == "text":
                local = f"_out_{pname}"
                deferred.append(f"var {local} *C.text")
                inner_args.append(f"&{local}")
                extra_returns.append(("string", local, f"goText({local})"))
                continue
            # A structure with no handle in this package (``PoseChain **result``)
            # -> the unsafe.Pointer a function returning one answers
            if stars == 2 and base.startswith("struct_"):
                local = f"_out_{pname}"
                deferred.append(f"var {local} *C.{base}")
                inner_args.append(f"&{local}")
                extra_returns.append(("unsafe.Pointer", local, f"unsafe.Pointer({local})"))
                continue
            # Scalar slice output (``TimestampTz **time_bins`` and friends)
            # is left as TODO: the parallel output array needs post-call
            # unsafe.Slice + element conversion alongside the primary array
            # return, and that wiring is not yet plumbed through the
            # body-assembly pass.  Affects the ``*_split`` and
            # ``tpoint_as_mvtgeom`` families.
            # Wrapped opaque single-pointer output (``Span *result`` etc.):
            # MEOS writes into a caller-allocated struct; allocate one and
            # surface the pointer back as the typed wrapper.
            if stars == 1 and base in WRAPPER_TYPES:
                go_type, ctor = WRAPPER_TYPES[base]
                local = f"_out_{pname}"
                deferred.append(f"var {local} C.{base}")
                inner_args.append(f"&{local}")
                extra_returns.append((go_type, local, ctor.replace("$res", f"&{local}")))
                continue
            # Scalar output (`double * result`, `bool * value`, etc.)
            if stars == 1 and base in TYPE_MAP:
                go_type = TYPE_MAP[base].go_type
                local = f"_out_{pname}"
                deferred.append(f"var {local} C.{base}")
                inner_args.append(f"&{local}")
                # TYPE_MAP entries use the legacy ``{}`` placeholder; the
                # emitter's substitution dialect is ``$x``.
                from_c = (TYPE_MAP[base].from_c or "$x").replace("{}", "$x")
                extra_returns.append((go_type, local, from_c.replace("$x", local)))
                continue
            return EmittedFunc(go_name, _todo_stub(c_name, "unhandled OUTPUT_SCALAR shape " + ptype), True)

        # Metadata-declared output array (e.g. ``time_bins TimestampTz **``,
        # ``space_bins GSERIALIZED ***``).  Allocate the appropriately-typed
        # local; the body-assembly pass below converts to a Go slice using
        # the primary length.
        if p["name"] in declared_output_arrays:
            base, stars = _strip_qualifiers(ptype)
            local = f"_out_{pname}"
            if stars == 2 and base in TYPE_MAP and base != "text":
                deferred.append(f"var {local} *C.{base}")
                inner_args.append(f"&{local}")
                extra_returns.append((
                    f"[]{TYPE_MAP[base].go_type}",
                    local,
                    f"@SLICE_SCALAR:{local}:{base}",
                ))
                continue
            if stars == 3 and base in WRAPPER_TYPES:
                go_elem = WRAPPER_TYPES[base][0]
                deferred.append(f"var {local} **C.{base}")
                inner_args.append(f"&{local}")
                extra_returns.append((
                    f"[]{go_elem}",
                    local,
                    f"@SLICE_WRAPPED:{local}:{base}",
                ))
                continue
            if stars == 2 and base in WRAPPER_TYPES:
                go_elem = WRAPPER_TYPES[base][0]
                deferred.append(f"var {local} *C.{base}")
                inner_args.append(f"&{local}")
                extra_returns.append((
                    f"[]{go_elem}",
                    local,
                    f"@SLICE_WRAPPED_2:{local}:{base}",
                ))
                continue

        # INPUT path -------------------------------------------------------
        base, stars = _strip_qualifiers(ptype)

        # Counted-array input: ``T ** xs`` paired with the next ``int
        # count`` (already marked ARRAY_LENGTH).  Lowered to a Go slice of
        # the wrapped element.
        if stars == 2 and base in WRAPPER_TYPES and i + 1 < len(params) and classes[i + 1] == "ARRAY_LENGTH":
            elem_go, _ = WRAPPER_TYPES[base]
            slice_go = f"[]{elem_go}"
            local = f"_c_{pname}"
            deferred.append(f"{local} := make([]*C.{base}, len({pname}))")
            deferred.append(f"for _i, _v := range {pname} {{ {local}[_i] = _v._inner }}")
            ptr_expr = f"(**C.{base})(unsafe.Pointer(&{local}[0]))" if base != "uint8_t" else f"&{local}[0]"
            go_args.append(f"{pname} {slice_go}")
            inner_args.append(ptr_expr)
            continue

        # text** array input + count -> []string (textset_make and family).
        if stars == 2 and base == "text" and i + 1 < len(params) and classes[i + 1] == "ARRAY_LENGTH":
            local = f"_c_{pname}"
            deferred.append(f"{local} := make([]*C.text, len({pname}))")
            deferred.append(f"for _i, _v := range {pname} {{ {local}[_i] = cText(_v) }}")
            deferred.append(f"defer func() {{ for _, _t := range {local} {{ C.free(unsafe.Pointer(_t)) }} }}()")
            go_args.append(f"{pname} []string")
            inner_args.append(f"(**C.text)(unsafe.Pointer(&{local}[0]))")
            continue

        # Scalar slice input: ``const int *values`` etc. paired with count.
        if stars == 1 and "const" in ptype and base in {"int", "double", "DateADT", "TimestampTz"} and i + 1 < len(params) and classes[i + 1] == "ARRAY_LENGTH":
            slice_go = f"[]{TYPE_MAP[base].go_type}"
            local = f"_c_{pname}"
            deferred.append(f"{local} := make([]C.{base}, len({pname}))")
            if TYPE_MAP[base].go_type == "int":
                deferred.append(_narrow_each(local, base, pname, f"{go_name}({pname})"))
            else:
                deferred.append(f"for _i, _v := range {pname} {{ {local}[_i] = C.{base}(_v) }}")
            go_args.append(f"{pname} {slice_go}")
            inner_args.append(f"&{local}[0]")
            continue

        # Byte-buffer input: ``const uint8_t *wkb`` + ``size_t size``.
        if stars == 1 and "const" in ptype and base == "uint8_t" and i + 1 < len(params) and classes[i + 1] == "ARRAY_LENGTH":
            go_args.append(f"{pname} []byte")
            inner_args.append(f"(*C.uint8_t)(unsafe.Pointer(&{pname}[0]))")
            continue

        go_t, c_cast, _ = _go_type_for(ptype)
        if go_t is None:
            return EmittedFunc(go_name, _todo_stub(c_name, "unsupported param " + ptype), True)
        go_args.append(f"{pname} {go_t}")
        if c_cast is None:
            inner_args.append(pname)
        elif go_t == "string" and p["name"] in nullable:
            # A string MEOS accepts as NULL (``shape.nullable``) is a *string, and nil
            # passes NULL.
            go_args[-1] = f"{pname} *string"
            local = f"_c_{pname}"
            deferred.append(f"var {local} *C.{base}")
            deferred.append(f"if {pname} != nil {{")
            deferred.append(f"\t{local} = {c_cast.replace('$x', '*' + pname)}")
            deferred.append(f"\tdefer C.free(unsafe.Pointer({local}))")
            deferred.append("}")
            inner_args.append(local)
        else:
            cast_expr = c_cast.replace("$x", pname)
            if go_t == "int" and base in _NARROW_C:
                cast_expr = c_cast.replace(
                    "$x", _narrow(pname, f"{go_name}({pname})", f"_n_{pname}", deferred, base))
            if go_t == "string":
                local = f"_c_{pname}"
                deferred.append(f"{local} := {cast_expr}")
                deferred.append(f"defer C.free(unsafe.Pointer({local}))")
                inner_args.append(local)
            else:
                inner_args.append(cast_expr)

    # Assemble Go signature ----------------------------------------------
    sig_args = ", ".join(go_args)
    all_returns: list[str] = []
    if is_array_return:
        all_returns.append(ret_go)
    elif return_c != "void":
        all_returns.append(ret_go)
    for go_type, _, _ in extra_returns:
        all_returns.append(go_type)

    ret_sig = _result_signature(all_returns)

    # Assemble Go body ----------------------------------------------------
    body_lines = []
    body_lines.extend("\t" + d for d in deferred)
    body_lines.append(_ERRNO_RESET)
    call = f"C.{_c_callee(c_name)}({', '.join(inner_args)})"

    if is_array_return:
        # Slice length resolution order:
        #  1. shape.arrayReturn metadata (array_length_source pre-set)
        #  2. OUTPUT_COUNT C local captured during param walk
        #  3. len() of an ARRAY_LENGTH input slice
        if array_count_local:
            count_expr = f"int({array_count_local})"
        else:
            count_expr = array_length_source
        body_lines.append(f"\tres := {call}")
        body_lines.append(_ERRNO_GUARD)
        body_lines.append(f"\t_n := {count_expr}")
        if array_elem_go == "byte":
            # WKB byte buffer; cast (*C.uint8_t -> []byte via unsafe.Slice).
            body_lines.append("\t_slice := unsafe.Slice((*byte)(unsafe.Pointer(res)), _n)")
            body_lines.append("\t_out := make([]byte, _n)")
            body_lines.append("\tcopy(_out, _slice)")
            body_lines.append("\treturn _out, nil")
        else:
            base, stars = _array_return_info(return_c)
            elem_c = f"*C.{base}" if stars == 2 else f"C.{base}"
            body_lines.append(f"\t_slice := unsafe.Slice((*{elem_c})(unsafe.Pointer(res)), _n)")
            body_lines.append(f"\t_out := make({ret_go}, _n)")
            body_lines.append("\tfor _i, _e := range _slice {")
            body_lines.append(f"\t\t_out[_i] = {array_elem_ctor.replace('$x', '_e')}")
            body_lines.append("\t}")
            body_lines.append("\treturn _out, nil")
    elif return_c == "void":
        if extra_returns:
            body_lines.append(f"\t{call}")
            body_lines.append(_ERRNO_GUARD)
            tail = ", ".join(c2g for _, _, c2g in extra_returns)
            tail = _expand_slice_markers(tail, body_lines, array_count_local, array_length_source)
            body_lines.append(f"\treturn {tail}, nil")
        else:
            body_lines.append(f"\t{call}")
            body_lines.append(_ERRNO_GUARD)
            body_lines.append("\treturn nil")
    else:
        # ``_cret`` (not ``res``) so the result local never collides with a C
        # parameter named ``res`` (e.g. h3_uncompact_cells' resolution arg).
        body_lines.append(f"\t_cret := {call}")
        body_lines.append(_ERRNO_GUARD)
        free_cret = _free_returned_string(return_c)
        if free_cret:
            body_lines.append(free_cret.lstrip("\n"))
        return_expr = ("takeString(_cret, _size)" if string_size_outs
                       else ret_from_c.replace("$x", "_cret"))
        if extra_returns:
            tail = ", ".join(c2g for _, _, c2g in extra_returns)
            tail = _expand_slice_markers(tail, body_lines, array_count_local, array_length_source)
            body_lines.append(f"\treturn {return_expr}, {tail}, nil")
        else:
            body_lines.append(f"\treturn {return_expr}, nil")

    code = (
        f"// {go_name} wraps MEOS C function {c_name}.\n"
        f"func {go_name}({sig_args}){ret_sig} {{\n"
        + "\n".join(body_lines)
        + "\n}\n"
    )
    _record(c_name, go_name, go_args, all_returns)
    return EmittedFunc(go_name, code, False)


# The C integers narrower than a Go int a Go int is passed to, each with the
# checked reader of its width (#Int32Of, #Uint32Of) and the Go type it answers.
_NARROW_C = {"int": ("Int32Of", "int32"), "int32_t": ("Int32Of", "int32"),
             "unsigned int": ("Uint32Of", "uint32"), "uint32_t": ("Uint32Of", "uint32")}


def _narrow(expr: str, op: str, local: str, deferred: list[str], base: str) -> str:
    """Read the Go int ``expr`` as ``local`` of the width of the C integer ``base``
    through its checked reader (#_NARROW_C), the wrapper answering its error, named
    ``op``, when the integer cannot hold it."""
    reader, go_type = _NARROW_C[base]
    deferred.append(f"var {local} {go_type}")
    deferred.append(f"if {local}, _err = {reader}({expr}, \"{op}\"); _err != nil {{\n\t\treturn\n\t}}")
    return local


def _narrow_each(local: str, base: str, src: str, op: str) -> str:
    """The loop filling the C array ``local`` from the []int ``src`` through
    Int32Of, the wrapper answering its error, named ``op``, for an element out of
    the int32 range."""
    return (f"for _i, _v := range {src} {{\n"
            f"\t\t_w, _e := Int32Of(_v, \"{op}\")\n"
            f"\t\tif _e != nil {{\n\t\t\t_err = _e\n\t\t\treturn\n\t\t}}\n"
            f"\t\t{local}[_i] = C.{base}(_w)\n\t}}")


def _expand_slice_markers(tail: str, body_lines: list[str], count_local: str | None,
                          array_length_source: str | None) -> str:
    """Resolve ``@SLICE_*`` placeholders left by output-array emission.

    The marker carries everything we need (kind, C local, base type) to
    synthesise both the unpacking statements and the final Go expression
    used in the return tuple.  Statements are appended to ``body_lines``;
    the substituted expression replaces the marker in the tail string."""
    if "@SLICE_" not in tail:
        return tail
    length_expr = f"int({count_local})" if count_local else array_length_source

    def _resolve(marker: str) -> str:
        kind, local, base = marker.split(":", 2)
        out_local = f"{local}_go"
        if kind == "@SLICE_SCALAR":
            elem_c = f"C.{base}"
            elem_go = TYPE_MAP[base].go_type
            from_c = (TYPE_MAP[base].from_c or "$x").replace("{}", "$x").replace("$x", "_e")
            body_lines.append(f"\t_slice_{local} := unsafe.Slice({local}, {length_expr})")
            body_lines.append(f"\t{out_local} := make([]{elem_go}, {length_expr})")
            body_lines.append(f"\tfor _i, _e := range _slice_{local} {{ {out_local}[_i] = {from_c} }}")
            return out_local
        if kind == "@SLICE_WRAPPED_2":
            go_elem, ctor = WRAPPER_TYPES[base]
            ctor_expr = ctor.replace("$res", "_e")
            elem_c = f"*C.{base}"
            body_lines.append(f"\t_slice_{local} := unsafe.Slice({local}, {length_expr})")
            body_lines.append(f"\t{out_local} := make([]{go_elem}, {length_expr})")
            body_lines.append(f"\tfor _i, _e := range _slice_{local} {{ {out_local}[_i] = {ctor_expr} }}")
            return out_local
        if kind == "@SLICE_WRAPPED":
            # Triple pointer: ``T ***`` means the C function writes a
            # ``T **`` (an array of N pointers) to ``*local``.
            go_elem, ctor = WRAPPER_TYPES[base]
            ctor_expr = ctor.replace("$res", "_e")
            body_lines.append(f"\t_slice_{local} := unsafe.Slice({local}, {length_expr})")
            body_lines.append(f"\t{out_local} := make([]{go_elem}, {length_expr})")
            body_lines.append(f"\tfor _i, _e := range _slice_{local} {{ {out_local}[_i] = {ctor_expr} }}")
            return out_local
        return marker

    # Substitute every marker; ordering is preserved because we walk the
    # comma-separated expression left to right.
    out_pieces = []
    for piece in tail.split(", "):
        if piece.startswith("@SLICE_"):
            out_pieces.append(_resolve(piece))
        else:
            out_pieces.append(piece)
    return ", ".join(out_pieces)


def _todo_stub(c_name: str, reason: str) -> str:
    return (
        f"// TODO {c_name}: {reason}\n"
        f"// func {_go_name(c_name)}(...) {{ /* not yet handled by codegen */ }}\n"
    )


# Driver ----------------------------------------------------------------

# The package-global #cgo directives (CFLAGS/LDFLAGS) live once here in cgo.go.
# cgo resolves each Go file's C references against THAT file's own preamble, so
# every generated file includes meos_declarations.h (see _PER_HEADER_PREAMBLE).
_CGO_FILE = """package functions

/*
// The installed libmeos describes itself: `pkg-config --cflags meos` reports
// its include dir together with the family macros it is compiled with, and
// `--libs` reports where to link it from. Both matter, because the public
// headers gate declarations on those macros (meos.h holds #if MEOS, #if
// POINTCLOUD and #if JSON blocks), so a hand-kept -D list that disagrees with
// the library either declares a symbol that cannot link or hides a family the
// library provides.
//
// Asking pkg-config also makes the binding relocatable: PKG_CONFIG_PATH selects
// which libmeos to build against, so a build points at a private prefix rather
// than inheriting whatever occupies a machine-wide directory. A prefix outside
// the loader's default search path needs LD_LIBRARY_PATH (or ldconfig).
#cgo pkg-config: meos

// H3 ships no pkg-config file, so the one dependency whose header the public
// MEOS headers expose (meos_h3.h includes <h3api.h>) names its include dir
// here.
#cgo darwin CFLAGS: -I/opt/homebrew/include/h3
#cgo linux CFLAGS: -I/usr/include/h3

#include <stddef.h>
#include <stdlib.h>
#include <string.h>
#include "meos_declarations.h"
*/
import "C"

import (
	"fmt"
	"runtime"
	"unsafe"
)

// Int32Of answers v as an int32, for a 32-bit C integer (int, int32_t) a Go int
// is passed to, or an error naming op and v when v is out of the int32 range:
// a value is refused, never wrapped.
func Int32Of(v int, op string) (int32, error) {
	return narrowed[int32](v, op, "an int32")
}

// Uint32Of answers v as a uint32, for an unsigned 32-bit C integer (uint32_t) a
// Go int is passed to, as #Int32Of answers an int32.
func Uint32Of(v int, op string) (uint32, error) {
	return narrowed[uint32](v, op, "a uint32")
}

// narrowed answers v as the narrower integer T when T holds it, which converting
// back to an int tells, and otherwise an error naming op, the type and v.
func narrowed[T int32 | uint32](v int, op, what string) (T, error) {
	if int(T(v)) != v {
		return 0, fmt.Errorf("%s takes %s, not %d", op, what, v)
	}
	return T(v), nil
}

// TakeBytes copies the n bytes a MEOS writer answered at p into Go memory and
// frees MEOS's buffer, as every wrapper answering a char * frees it once
// C.GoString has copied it (#_free_returned_string): the byte buffer of a WKB
// writer, whose length MEOS states through its size_t * out-parameter, becomes
// a []byte the caller owns. The n bytes are copied whole, for a length past the
// int range C.GoBytes takes as well. A nil buffer answers nil.
func TakeBytes(p unsafe.Pointer, n uint64) []byte {
	if p == nil {
		return nil
	}
	defer C.meos_free(p)
	out := make([]byte, n)
	copy(out, unsafe.Slice((*byte)(p), n))
	return out
}

// Free releases a block the C allocator allocated: the copy a Take*Array helper
// makes of an element of a structure the object model gives no copy. What MEOS
// answers, meos_free releases (MeosFree), as #TakeBytes releases the buffer it
// copies.
func Free(p unsafe.Pointer) {
	C.free(p)
}

// TakeText copies the string of the text MEOS answered at p, an element of an
// array of texts, and frees the text with the string text_to_cstring makes of
// it: a text crosses as a Go string, alone (TYPE_MAP's `text *`) or as an
// element of an array. A nil text answers "".
func TakeText(p unsafe.Pointer) string {
	return goText((*C.text)(p))
}

// TakeString copies the C string MEOS answered at p, an element of an array of
// strings, and frees it, as #TakeText copies an element of an array of texts. A nil
// string answers "".
func TakeString(p unsafe.Pointer) string {
	if p == nil {
		return ""
	}
	defer C.meos_free(p)
	return C.GoString((*C.char)(p))
}

// goText copies the string of a text MEOS answered, which the caller owns (the
// catalog's `ownership: caller` of every function answering a `text *`), and
// frees the text with the string text_to_cstring makes of it, as a wrapper frees
// a `char *` it answers once C.GoString has copied it (#_free_returned_string).
// A nil text answers "".
func goText(t *C.text) string {
	if t == nil {
		return ""
	}
	defer C.meos_free(unsafe.Pointer(t))
	s := C.text_to_cstring(t)
	defer C.meos_free(unsafe.Pointer(s))
	return C.GoString(s)
}

// cText answers the text cstring_to_text makes of s for a MEOS function taking
// it, freeing the C string it is made from; the wrapper frees the text once
// the call returns.
func cText(s string) *C.text {
	cs := C.CString(s)
	defer C.free(unsafe.Pointer(cs))
	return C.cstring_to_text(cs)
}

// MakeTexts answers the texts cstring_to_text makes of the strings, an array of
// texts a MEOS function takes, and the function freeing them once the call
// returns.
func MakeTexts(strs []string) ([]unsafe.Pointer, func()) {
	out := make([]unsafe.Pointer, len(strs))
	for i, str := range strs {
		out[i] = unsafe.Pointer(cText(str))
	}
	return out, func() {
		for _, t := range out {
			C.meos_free(t)
		}
	}
}

// MakeNullableTexts answers the texts of the strings as #MakeTexts does, for an array
// MEOS reads a NULL element of: a nil string is a NULL text, the JSON null of an
// object being made.
func MakeNullableTexts(strs []*string) ([]unsafe.Pointer, func()) {
	out := make([]unsafe.Pointer, len(strs))
	for i, str := range strs {
		if str != nil {
			out[i] = unsafe.Pointer(cText(*str))
		}
	}
	return out, func() {
		for _, t := range out {
			if t != nil {
				C.meos_free(t)
			}
		}
	}
}

// Pointers gathers the pointer of each element, an array of values a MEOS function
// takes, as #MakeTexts makes the texts of an array of strings. A nil element is a
// NULL, which MobilityDB refuses in an array, with the error it raises.
func Pointers[T interface {
	comparable
	Pointer() unsafe.Pointer
}](elems []T) ([]unsafe.Pointer, error) {
	var null T
	out := make([]unsafe.Pointer, len(elems))
	for i, e := range elems {
		if e == null {
			return nil, fmt.Errorf("null array element not allowed in this context")
		}
		out[i] = e.Pointer()
	}
	return out, nil
}

// InStep answers an error when an array holds m elements and the one MEOS reads it
// in step with, off the one count the call states, holds n: MEOS reads the shorter
// one past its end. The names are those of the two arrays.
func InStep(first string, n int, other string, m int) error {
	if n != m {
		return fmt.Errorf("%s and %s are read in step, so they hold the same number of elements, not %d and %d",
			first, other, n, m)
	}
	return nil
}

// Block lays out a block of values, the rows a caller states as one slice each, as
// the elements MEOS reads row by row, with its height and its width. A nil element
// is a NULL: it passes the value null and its flag is set. The rows hold the same
// number of elements, and name is the argument a refusal names; a nil block is one
// the call goes without where MEOS accepts it (optional).
func Block[T any](name string, block [][]*T, null T, optional bool) (elems []T, nulls []bool, height, width int, err error) {
	if block == nil && optional {
		return nil, nil, 0, 0, nil
	}
	if len(block) == 0 || len(block[0]) == 0 {
		return nil, nil, 0, 0, fmt.Errorf("%s is a block of one row or more, each of one element or more", name)
	}
	height, width = len(block), len(block[0])
	for _, row := range block {
		if len(row) != width {
			return nil, nil, 0, 0, fmt.Errorf("the rows of %s hold the same number of elements, not %d and %d",
				name, width, len(row))
		}
		for _, e := range row {
			nulls = append(nulls, e == nil)
			if e == nil {
				elems = append(elems, null)
			} else {
				elems = append(elems, *e)
			}
		}
	}
	return elems, nulls, height, width, nil
}

// takeString copies the string a MEOS writer answered at p into Go memory for the
// size MEOS states through its size_t * out-parameter, the terminator included, as
// #TakeBytes copies a buffer for its length. A nil string, for which MEOS wrote no
// size, answers "" as C.GoString does. The wrapper frees the buffer.
func takeString(p *C.char, size C.size_t) string {
	if p == nil {
		return ""
	}
	return string(unsafe.Slice((*byte)(unsafe.Pointer(p)), size-1))
}

@ERRORS@
// meosError reads the out-of-band state MEOS sets when a call fails, and
// clears it so a stale code cannot condemn the next, innocent call.  It
// returns nil when the call succeeded.
//
// The returned value can never answer this on its own: every MEOS sentinel is
// a legitimate value of its own return type -- INT_MAX is a count, DBL_MAX is
// a distance, and a bool has no spare value at all.  So no generated wrapper
// compares against a sentinel; each consults this instead.
//
// Install meos_initialize_noexit_error_handler (wrapped as
// MeosInitializeNoexitErrorHandler) once per process before calling anything
// else: the default handler ends the process. One handler serves every thread,
// and meos_initialize keeps it.
//
// The state is of the operating-system thread, so the caller holds its thread,
// as beginCall does.
func meosError() error {
	if code := int(C.meos_errno()); code != 0 {
		C.meos_errno_reset()
		return newMeosException(code)
	}
	return nil
}

// beginCall holds the goroutine on its operating-system thread and clears the
// error state of that thread: MEOS keeps the state per thread, and Go may move
// a goroutine to another thread between two cgo calls, where meosError would
// read the state of another call. endCall releases the thread.
func beginCall() {
	runtime.LockOSThread()
	C.meos_errno_reset()
}

// endCall releases the thread beginCall holds. The two nest, so a goroutine its
// caller holds on a thread stays there.
func endCall() {
	runtime.UnlockOSThread()
}
"""

_PER_HEADER_PREAMBLE = """package functions

/*
#include "meos_declarations.h"
*/
import "C"
import (
\t"unsafe"
)

var _ = unsafe.Pointer(nil)

"""


def generate(idl_path: Path, out_dir: Path) -> dict:
    idl = json.loads(idl_path.read_text())
    configure(idl)
    out_dir.mkdir(parents=True, exist_ok=True)

    groups, includes = header_plan(idl)
    bound = [e for e in idl["functions"]
             if not e.get("vendored") and _family_enabled(e)]
    entries_by_file: dict[str, list[dict]] = {h: [] for h in groups}
    for entry in bound:
        if entry["file"] in entries_by_file:
            entries_by_file[entry["file"]].append(entry)

    stats = {"emitted": 0, "skipped": 0, "explicit_skip": 0, "by_header": {}}
    corpus_parts: list[str] = []
    pending: dict[Path, str] = {}
    for header in groups:
        emitted_funcs = []
        local_emit = local_skip = local_explicit = 0
        for entry in entries_by_file[header]:
            if entry["name"] in SKIPPED_FUNCTIONS:
                continue
            if _references_opaque(entry):
                continue
            ef = emit_function(entry)
            emitted_funcs.append(ef)
            if ef.skipped:
                # Differentiate explicit meta-driven skips (declared
                # non-wrappable) from honest TODOs (shape the generator
                # could not resolve).
                if "skip:" in ef.code:
                    local_explicit += 1
                else:
                    local_skip += 1
            else:
                local_emit += 1
        stats["by_header"][header] = (local_emit, local_skip, local_explicit)
        stats["emitted"] += local_emit
        stats["skipped"] += local_skip
        stats["explicit_skip"] += local_explicit

        out_file = out_dir / f"meos_{header.replace('.h', '')}.go"
        # One blank line between two wrappers and none after the last, as gofmt writes a
        # file: each wrapper ends its own line.
        funcs_code = "\n".join(e.code.rstrip("\n") + "\n" for e in emitted_funcs)
        corpus_parts.append(funcs_code)
        pending[out_file] = _PER_HEADER_PREAMBLE + funcs_code

    if UNMAPPED:
        raise SystemExit(
            "codegen: the catalog types these slots with a name that is no C type, "
            "structure, enum, callback or typedef it states; no binding is generated:\n"
            + "\n".join(f"  {fn}: {slot}: {canonical}" for fn, slot, canonical in UNMAPPED))

    # One file per header the plan names, so the files of a header it no longer names
    # leave with the run that drops it
    for stale in out_dir.glob("meos_*.go"):
        stale.unlink()
    for out_file, body in pending.items():
        out_file.write_text(_OPENING + body)

    # The C declarations every generated file's preamble includes
    (out_dir / "meos_declarations.h").write_text(
        _OPENING + declarations_header(idl, includes))

    # The cgo directives live next to the generated wrappers, Go's cgo machinery merging
    # them across files, with the copy helpers of the array returns (#array_takers)
    (out_dir / "cgo.go").write_text(
        _OPENING + _CGO_FILE.replace("@ERRORS@", meos_errors(idl)) + array_takers(idl)
        + array_makers(idl))

    # The casts of the time types of Go through the wrappers of the MEOS
    # conversions, copied verbatim beside them (as PyMEOS-CFFI copies
    # builder/templates/functions.py ahead of its generated wrappers).
    (out_dir / "casts.go").write_text(
        _OPENING + (Path(__file__).parent / "templates" / "casts.go.tmpl").read_text())

    # The version of GoMEOS under its own name, beside the generated MeosVersion
    (out_dir / "version.go").write_text(_OPENING + binding_version())

    # The type layer (opaque handle structs + enums) the wrappers depend on,
    # restricted to the types the emitted wrappers actually reference.
    (out_dir / "types.go").write_text(
        _OPENING + emit_types(idl, "\n".join(corpus_parts)))
    return stats


if __name__ == "__main__":
    here = Path(__file__).parent
    # The generated flat FFI layer is the ``functions`` package at the repo
    # root (mirrors JMEOS ``functions`` / ``pymeos_cffi.functions``): the thin
    # I/O shell over MEOS that ``go build ./...`` compiles alongside the OO
    # ``gomeos`` package.
    stats = generate(here / "meos-idl.json", here.parent / "functions")
    print(f"Emitted {stats['emitted']} idiomatic wrappers")
    print(f"Skipped {stats['skipped']} as TODO (unresolved signature shape)")
    print(f"Excluded {stats['explicit_skip']} via meta/meos-meta.json shape.skip declarations")
    for h, (e, s, sk) in stats["by_header"].items():
        print(f"  {h}: {e} emitted, {s} TODO, {sk} explicit-skip")
