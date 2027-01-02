#!/usr/bin/env python3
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

# BINDING-HEADER-PARSE-OK: this generator reads only the meos-idl.json catalog,
# never a C header; the catalog is the binding's single source of truth.
"""Generate the GoMEOS object layer from MEOS-API's meos-idl.json.

The catalog's ``objectModel`` is the ecosystem-wide statement of the class hierarchy
implicit in MEOS: ``lattice`` carries the temporal tree, ``companions`` the Box,
Collection and Value hierarchies, and ``classes.<Class>.methods`` assigns every public
MEOS function to the class it is a method of, under its canonical camelCase ``ooName``.
This projects that model onto Go -- one type per model class, the model's parent edge
spelled as struct embedding, and one method per assigned function delegating to the
wrapper ``codegen.py`` emits for the same function.

THE WRAPPER SIGNATURES COME FROM ``codegen.SIGNATURES``, never from the raw C parameter
list, so the two generators cannot disagree about a folded out-parameter: MEOS declares
``bool tbool_value_at_timestamptz(..., bool *value)`` and the emitted wrapper takes three
arguments and answers two values, which no C signature states.  That table is filled by
RUNNING the flat generator, so which functions have a wrapper is decided in exactly one
place; this file holds no second copy of what that generator skips.

Go spells inheritance as embedding, so ``TBool`` embeds ``TAlpha`` embeds ``Temporal``
and a parent's methods are promoted. Every instance is a handle to the MEOS value, and
the two packages exchange one across ``unsafe.Pointer`` -- cgo types are package-scoped,
so ``*C.Temporal`` in ``functions`` and here are different Go types and the pointer is
the only shared currency.

Usage:
    python3 tools/objectgen.py path/to/meos-idl.json [--report]

Regenerates functions/ (through codegen) and writes types/*.go, replacing that directory.
"""

from __future__ import annotations

import argparse
import json
import sys
import re
from collections import defaultdict
from dataclasses import dataclass
from pathlib import Path

import codegen
from license_banner import generated

PACKAGE = "types"
FUNCTIONS_IMPORT = "github.com/MobilityDB/GoMEOS/functions"

# The C structs that carry the Temporal header and are discriminated by its ``subtype``
# field. A pointer to any of them is a Temporal at the surface, exactly as MEOS.NET's
# object layer resolves them, because the concrete class is the product leaf x subtype
# and the leaf family carries by far the larger surface.
TEMPORAL_STRUCTS = ("Temporal", "TInstant", "TSequence", "TSequenceSet")

GO_KEYWORDS = {
    "break", "case", "chan", "const", "continue", "default", "defer", "else",
    "fallthrough", "for", "func", "go", "goto", "if", "import", "interface", "map",
    "package", "range", "return", "select", "struct", "switch", "type", "var",
}

# Acronym runs kept upper case so a Go name reads the way the catalog's own camelCase
# name does: ``asMFJSON`` becomes ``AsMFJSON`` rather than ``AsMfjson``.
ACRONYMS = {"mfjson", "geojson", "wkb", "wkt", "ewkb", "ewkt", "hexwkb", "hexewkb",
            "srid", "json", "jsonb", "mvt", "gml", "kml", "de9im", "id", "url"}


def pascal(name: str) -> str:
    """The Go exported spelling of a catalog camelCase ``ooName``."""
    out, word = [], []

    def flush():
        if not word:
            return
        w = "".join(word)
        out.append(w.upper() if w.lower() in ACRONYMS else w[:1].upper() + w[1:])
        word.clear()

    for ch in name:
        if ch in "_-":
            flush()
            continue
        if ch.isupper() and word:
            flush()
        word.append(ch)
    flush()
    return "".join(out) or name


def ident(name: str) -> str:
    """A Go parameter name, kept clear of the keywords and of `x`, the receiver of
    every method #Generator.receiver declares (raster_set_values names a column x)."""
    return name + "_" if name in GO_KEYWORDS or name == "x" else name


def zero(go_type: str) -> str:
    """The zero value of a Go type, for the error and absent returns."""
    if go_type.startswith("*") or go_type.startswith("[]") or go_type == "unsafe.Pointer":
        return "nil"
    if go_type == "string":
        return '""'
    if go_type == "bool":
        return "false"
    return "0"


def c_type(slot: dict | None) -> str:
    """The C type of a catalog slot, its `canonical`: the type spelled as C
    standard names (`uint8_t *`, `int32_t`), which every binding keys on. The
    `cType` / `c` field states the header's spelling (`uint8 *`, `int32`), which
    no reading here depends on."""
    return (slot or {}).get("canonical") or ""


# The suffix a concrete class takes for each template subtype, as MEOS.NET's
# tools/objectgen.py names them.
SUBTYPE_SUFFIX = {"TInstant": "Inst", "TSequence": "Seq", "TSequenceSet": "SeqSet"}


def with_readable_names(om: dict) -> dict:
    """The object model with each member the catalog gives a `readableName`
    (`everLessThan` on `eLessThan`, `temporalDwithin` on `tDwithin`) also stated
    under that name, so the class carries the method of each name, built as
    #method_for builds every member and grouped with the overloads of its name.
    The catalog states the names (parser/readable.py of MEOS-API); the binding
    keeps no rule of its own, as #Model reads `enums[].text`."""
    classes = {}
    for cls, spec in (om.get("classes") or {}).items():
        spec = dict(spec)
        for kind in ("methods", "operators"):
            members = spec.get(kind) or []
            spec[kind] = members + [dict(e, ooName=e["readableName"])
                                    for e in members if e.get("readableName")]
        classes[cls] = spec
    return dict(om, classes=classes)


class Model:
    """The class hierarchy the catalog defines, indexed for emission."""

    def __init__(self, idl: dict):
        self.idl = idl
        self.om = with_readable_names(idl["objectModel"])
        self.functions = {f["name"]: f for f in idl["functions"]}
        # The text pair of each enumeration the catalog gives one (`enums[].text`:
        # `interptype_name` and `interptype_from_string` for interpType), as
        # #enum_text of MEOS.NET's tools/objectgen.py reads it.
        self.enum_text: dict[str, dict] = {
            e["name"]: e["text"] for e in idl.get("enums", []) if e.get("name") and e.get("text")}
        self.parent: dict[str, str | None] = {}
        self.ctype: dict[str, str] = {}
        self.meostype: dict[str, str] = {}      # class -> the MeosType it stands for
        self.wrap_root: dict[str, str] = {}
        self._build()

    def _build(self) -> None:
        # A leaf naming one type stands for it, as #_build of MEOS.NET's
        # tools/objectgen.py reads the lattice and the companions.
        for name, node in self.om["lattice"].items():
            self.parent[name] = node["parent"]
            temptypes = node.get("temptypes") or []
            if node.get("kind") == "leaf" and len(temptypes) == 1:
                self.meostype[name] = temptypes[0]

        # The template subtypes are classes of their own, under the root.
        for value in self.om["axes"]["subtype"]["values"]:
            cls = value.get("class")
            if cls:
                self.parent[cls] = "Temporal"

        # A concrete class is `<leaf><suffix>` and embeds its leaf, so it
        # carries the leaf's family surface (TGeomPointSeq the methods of
        # TGeomPoint), as #_build of MEOS.NET's tools/objectgen.py makes the
        # leaf its base.
        # The template subtype of each concrete class, as MEOS.NET's Model.subtype_of.
        self.subtype_of: dict[str, str] = {}
        for leaf in [n for n, v in self.om["lattice"].items()
                     if isinstance(v, dict) and v.get("kind") == "leaf"]:
            for subtype, suffix in SUBTYPE_SUFFIX.items():
                if leaf + suffix in self.om["classes"]:
                    self.parent[leaf + suffix] = leaf
                    self.subtype_of[leaf + suffix] = subtype

        for family in [k for k in self.om["companions"] if not k.startswith("_")]:
            for name, node in self.om["companions"][family]["nodes"].items():
                if name.startswith("_"):
                    continue
                self.parent[name] = node["parent"]
                if node.get("temptype"):
                    self.meostype[name] = node["temptype"]

        # What a class's instances point to is the catalog's to say, so every class
        # takes the cType the model derives from MEOS's own signatures. A binding
        # holding that map itself cannot reach a class the model gains.
        for name, spec in self.om["classes"].items():
            if spec.get("cType"):
                self.ctype[name] = spec["cType"]
            self.parent.setdefault(name, None)

        # A pointer to a C struct is wrapped in the SHALLOWEST class carrying it, so a
        # GSERIALIZED * is a Geo and its Geometry and Geography leaves stay distinct
        # classes under it, exactly as a Set * is a Set.
        for name, ct in self.ctype.items():
            best = self.wrap_root.get(ct)
            if best is None or self.depth(name) < self.depth(best):
                self.wrap_root[ct] = name

    def depth(self, cls: str) -> int:
        d, seen = 0, {cls}
        p = self.parent.get(cls)
        while p and p not in seen:
            seen.add(p)
            d += 1
            p = self.parent.get(p)
        return d

    def ancestors(self, cls: str) -> list[str]:
        out, seen = [], {cls}
        p = self.parent.get(cls)
        while p and p not in seen:
            out.append(p)
            seen.add(p)
            p = self.parent.get(p)
        return out

    def classes(self) -> list[str]:
        """Every type the layer declares, superclass included.

        A companion ROOT -- Box, Collection, Value -- is a parent edge in the model
        and carries no ``classes`` entry of its own, so emitting only what ``classes``
        names leaves each child embedding a type nothing declares. The set to emit is
        therefore the classes UNION everything named as a parent.
        """
        named = set(self.om["classes"])
        parents = {p for p in self.parent.values() if p}
        return sorted(named | parents)

    def class_for_ctype(self, struct: str) -> str | None:
        """The class a single pointer to this C struct is wrapped in."""
        if struct in TEMPORAL_STRUCTS:
            return "Temporal"
        return self.wrap_root.get(struct)


@dataclass
class Emitted:
    """A method #method_for emitted: the C function behind it, its Go name, its
    parameter declarations and names, its result clause, and whether it is a
    method on the value or a function of the class."""
    function: str
    name: str
    decl: list
    args: list
    result: str
    instance: bool


class Generator:
    def __init__(self, model: Model):
        self.m = model
        self.deferred: dict[str, list[str]] = defaultdict(list)
        # What #operator_methods records per class for its descendants: the names
        # its methods take, and each dispatching operator's result and cases.
        self.method_names: dict[str, set] = {}
        self.operator_cases: dict[str, dict] = {}
        self.emitted = 0
        self.last: Emitted | None = None
        # class -> {C function: instance method}, its ancestors' included, since
        # an embedded parent passes its methods down.
        self.class_functions: dict[str | None, dict[str, Emitted]] = {}
        # C function -> function of a class, for every class emitted before.
        self.static_functions: dict[str, Emitted] = {}
        # class -> the text writer its String calls.
        self.class_text_writer: dict[str | None, str | None] = {}
        # Every function of the package, since Go keeps one name per package.
        self.package_names: set[str] = set()
        # The Go handle each wrapper struct reaches the flat layer as, read from the
        # flat generator rather than restated: WRAPPER_TYPES is what decides it. Its
        # value carries the star and need not echo the struct -- GSERIALIZED reaches
        # Go as `*Geom` -- so the handle NAME is that value without the star, and it
        # is what `functions.<Handle>FromPointer` is called.
        self.handle_of = {c: go.lstrip("*") for c, (go, _) in codegen.WRAPPER_TYPES.items()}
        self.struct_of = {go: c for c, (go, _) in codegen.WRAPPER_TYPES.items()}
        self.scalars = set(t.go_type for t in codegen.TYPE_MAP.values())
        # A class the catalog marks byValue holds its value, never a pointer: a
        # grid cell, whose cType is the typedef the flat layer declares as a Go
        # alias of its width (codegen.TYPEDEF_ALIASES), so H3Index crosses as
        # functions.H3Index and this layer's H3Index is a type over it. The
        # by-value counterpart of #class_of_handle, which maps a pointer.
        self.value_of = {ct: cls for cls, ct in model.ctype.items()
                         if model.om["classes"].get(cls, {}).get("byValue")
                         and ct in codegen.TYPEDEF_ALIASES}
        self.byvalue = set(self.value_of.values())
        # The records of the rows the members answer (#rows_body): name -> its fields
        # and the SQL type of its row; and per class, the members an ancestor hands
        # down to it, its signatures naming one record a class.
        self.records: dict[str, tuple[list[tuple[str, str]], str]] = {}
        self.handed: dict[str, list[dict]] = defaultdict(list)
        # What the catalog says of each record of values answered together
        # (#answered_record).
        self.record_docs: dict[str, str] = {}
        # SQL type -> the class of its values (`tfloat` -> TFloat), read off each
        # class's MEOS type.
        self.sql_class = {t[2:].lower(): c for c, t in model.meostype.items()}

    def receiver(self, cls: str) -> str:
        """The receiver a method of the class is declared on, beside
        #class_of_handle: the value itself for a class held by value
        (#value_of), a pointer to the handle else."""
        return f"x {cls}" if cls in self.byvalue else f"x *{cls}"

    # -- marshalling ------------------------------------------------------

    def class_of_handle(self, go_type: str) -> str | None:
        """The model class behind a wrapper's ``*Handle`` Go type, if there is one."""
        if not go_type.startswith("*"):
            return None
        struct = self.struct_of.get(go_type)
        return self.m.class_for_ctype(struct) if struct else None

    def passthrough(self, go_type: str) -> bool:
        # A string the flat wrapper takes as *string is one MEOS accepts as NULL, and
        # its nil reaches the wrapper unchanged; #qualify spells it as it stands
        return (go_type in self.scalars or go_type in ("string", "*string", "bool",
                                                        "unsafe.Pointer")
                or self.classless_handle(go_type))

    def classless_handle(self, go_type: str) -> bool:
        """Whether a ``*Handle`` the flat layer declares stands for a structure no
        model class wraps (an Interval, a SkipList), as #class_of_handle reads the
        class a handle stands for: the method takes and answers the flat layer's
        own handle, `*functions.Interval`, built by its readers
        (`functions.IntervalIn`), as it passes an `unsafe.Pointer` through."""
        return (go_type.startswith("*") and go_type in self.struct_of
                and self.class_of_handle(go_type) is None)

    def qualify(self, go_type: str) -> str:
        """A passthrough type as this package must spell it.

        The flat generator declares the catalog's enums and named scalars as Go types
        of its OWN package -- `InterpType`, `NullHandleType`, `MeosType` -- so a
        method carrying one names it `functions.X` here. Go's predeclared types are all
        lower case, which is the discriminator, so a new enum needs no list entry.
        """
        prefix, base = "", go_type
        while base.startswith("[]"):
            prefix, base = prefix + "[]", base[2:]
        if base.startswith("*"):
            prefix, base = prefix + "*", base[1:]
        if base[:1].isupper():
            return f"{prefix}functions.{base}"
        return go_type

    def class_of_pointer(self, go_type: str, ctype: str | None) -> str | None:
        """The model class a slot the flat layer types as ``unsafe.Pointer`` holds,
        read from the slot's catalog C type, a single pointer to the structure the
        class's `cType` names, as #class_for_ctype reads a wrapper's struct: the
        flat layer passes every structure #WRAPPER_TYPES of tools/codegen.py names
        no handle for as a bare pointer, as MEOS.NET's flat layer passes every one
        as an IntPtr, and the class wraps it all the same, as its object layer
        does (`Raster.Add(Raster rast2)`)."""
        if go_type != "unsafe.Pointer" or not ctype:
            return None
        base = ctype.replace("const ", "").replace("struct ", "").strip()
        if not base.endswith("*") or base.endswith("**"):
            return None
        return self.m.class_for_ctype(base[:-1].strip())

    def enum_text_of(self, ctype: str | None) -> str | None:
        """The Go name of the from-string function of an enumeration slot whose
        text pair the catalog states and the flat layer emits, or None, as
        #enum_text of MEOS.NET's tools/objectgen.py reads it: such a slot takes
        its value as the SQL functions do, as text ('linear'), read by MEOS's own
        function, and the binding names no value on its own. A pair the flat layer
        lacks leaves the slot the Go enum."""
        if not ctype:
            return None
        text = self.m.enum_text.get(ctype.replace("const ", "").strip())
        if not text:
            return None
        reader = codegen.SIGNATURES.get(text["fromString"])
        if reader is None or codegen.SIGNATURES.get(text["name"]) is None:
            return None
        return reader.go_name

    def map_param(self, go_type: str, name: str, ctype: str | None = None) -> tuple[str, str] | None:
        """``(go type in this layer, the expression handed to the wrapper)``;
        `ctype` is the slot's catalog C type (#class_of_pointer)."""
        held = self.class_of_pointer(go_type, ctype)
        if held:
            return (f"*{held}", f"{name}.Pointer()")
        cls = self.class_of_handle(go_type)
        if cls:
            # THE DECLARED TYPE AND THE HANDLE ARE NOT THE SAME QUESTION. The surface
            # takes the CLASS a pointer is wrapped in -- TInstant, TSequence and
            # TSequenceSet all surface as Temporal -- while the wrapper wants the
            # handle IT declares, so the conversion reads the wrapper's own struct.
            # Only the pointer crosses, so the two need not agree.
            handle = self.handle_of.get(self.struct_of.get(go_type, ""))
            if handle is None:
                return None
            return (f"*{cls}", f"functions.{handle}FromPointer({name}.Pointer())")
        if go_type in self.value_of:
            # A value of a by-value class crosses as the flat layer's type.
            return (self.value_of[go_type], f"functions.{go_type}({name})")
        if self.passthrough(go_type):
            return (self.qualify(go_type), name)
        return None

    def map_return(self, go_type: str, expr: str, ctype: str | None = None) -> tuple[str, str] | None:
        """``(go type in this layer, the expression producing it)``; `ctype` is the
        result's catalog C type (#class_of_pointer)."""
        held = self.class_of_pointer(go_type, ctype)
        if held:
            return (f"*{held}", f"{held}FromPointer({expr})")
        cls = self.class_of_handle(go_type)
        if cls:
            return (f"*{cls}", f"{cls}FromPointer({expr}.Pointer())")
        if go_type in self.value_of:
            return (self.value_of[go_type], f"{self.value_of[go_type]}({expr})")
        if self.passthrough(go_type):
            return (self.qualify(go_type), expr)
        return None

    def blocks_of(self, f: dict, c_of: dict[str, str]) -> tuple[dict[str, dict], dict[str, str]]:
        """The blocks of rows a function takes, read as #blocks_of of MEOS.NET's
        tools/objectgen.py reads them: a layout a SQL signature states
        (`sqlSignatures[].inputShape`) with rows or columns is one slice of rows to the
        caller, and to MEOS its elements row by row, its rows, its columns, its count
        and either its NULL flags or the value a NULL element passes
        (`raster_set_values` takes the pixels of a block and the pixels it leaves).
        Answers the blocks by the parameter holding their elements and, by parameter,
        what the call passes for each other part."""
        blocks: dict[str, dict] = {}
        parts: dict[str, str] = {}
        for s in f.get("sqlSignatures") or []:
            for lay in (s.get("inputShape") or {}).values():
                if not (lay.get("rows") or lay.get("columns")):
                    continue
                name = codegen._go_param_name(lay["values"])
                base, _ = codegen._strip_qualifiers(c_of[name])
                maker, element, _kind = codegen.ARRAY_MAKERS[base]
                nulls = codegen._go_param_name(lay["nulls"]) if lay.get("nulls") else None
                blocks[name] = {"maker": maker, "element": element, "nulls": nulls,
                                "null": lay.get("nullElement") or ("false" if element == "bool" else "0")}
                for part, local in (("rows", f"_height_{name}"), ("columns", f"_width_{name}"),
                                    ("count", f"len(_elems_{name})"), ("nulls", f"_p_{nulls}")):
                    if lay.get(part):
                        parts[codegen._go_param_name(lay[part])] = local
        return blocks, parts

    # -- emission ---------------------------------------------------------

    def built_of_another(self, cls: str, f: dict) -> bool:
        """Whether SQL states the first argument of a constructor as a type of another
        class, as #builtOfAnother of MEOS.js codegen/ObjectGenerator.ts reads it. The C
        type cannot tell: tcbuffer_make, SQL tcbuffer(tgeompoint, tfloat), takes a
        `Temporal *`, as a value of TCBuffer is held, so it is TCBufferMake(tpoint,
        tfloat). A constructor with no SQL signature (temporal_copy) copies the value it
        is called on, which stays its receiver."""
        firsts = [self.sql_class.get((s.get("args") or [""])[0])
                  for s in f.get("sqlSignatures") or []]
        return bool(firsts) and all(
            c is not None and c != cls and c not in self.m.ancestors(cls)
            and cls not in self.m.ancestors(c) for c in firsts)

    def method_for(self, cls: str, entry: dict, receiver: str | None = None) -> str | None:
        """The Go method or class function of the catalog function `entry` names,
        as #method of MEOS.js codegen/ObjectGenerator.ts builds one for a method or
        an operator. `receiver` is the side of an operator its value stands on, as
        the object model states it (`receiver` of `classes.<C>.operators`): `right`
        makes the second parameter the receiver, so `add_float_raster` is the
        method `radd` of the raster it adds to."""
        oo = entry["ooName"]
        fname = entry["function"]
        sig = codegen.SIGNATURES.get(fname)
        if sig is None:
            self.deferred[cls].append(f"{oo}: {fname} has no emitted wrapper")
            return None
        f = self.m.functions.get(fname)
        if f is None:
            self.deferred[cls].append(f"{oo}: no catalog function {fname}")
            return None

        # A first parameter that is this class (or an ancestor of it) makes the
        # function a METHOD ON the value; anything else is a plain function of the
        # class, which is how Go spells a static. An array of values of the class
        # (`spans` of span_stats_make, which the shape lists in `inputArrays`) is
        # no value of it, so its function is a plain one taking the slice.
        family = {cls, *self.m.ancestors(cls)}
        arrays = {codegen._go_param_name(a["param"])
                  for a in (f.get("shape") or {}).get("inputArrays") or []}
        params = list(sig.params)
        # The catalog C type of each slot, by the Go name the flat layer gives it,
        # which #class_of_pointer reads for a slot the flat layer leaves bare
        c_of = {codegen._go_param_name(p["name"]): c_type(p) for p in f.get("params", [])}
        ret_c = c_type(f.get("returnType"))
        recv, recv_at = None, 0
        at = 1 if receiver == "right" else 0
        if len(params) > at and params[at][0] not in arrays and (self.class_of_handle(params[at][1]) in family
                                 or self.class_of_pointer(params[at][1],
                                                          c_of.get(params[at][0])) in family
                                 or self.value_of.get(params[at][1]) == cls) \
                and not (entry.get("role") == "constructor" and self.built_of_another(cls, f)):
            recv, recv_at = params.pop(at), at

        # A byte buffer travels as a []byte, as MEOS.NET's method_for reads the
        # catalog's shape: a `size_t *` the shape lists in `outParams` states the
        # length of the buffer the call answers, so it leaves the signature and
        # the buffer comes back as a []byte (functions.TakeBytes); a `uint8_t`
        # array the shape lists in `inputArrays` is taken as a []byte, the
        # parameter its length comes from filled with len().
        shape = f.get("shape") or {}
        length_out = next(
            (codegen._go_param_name(p["name"]) for p in f.get("params", [])
             if p["name"] in (shape.get("outParams") or [])
             and c_type(p).replace(" ", "") == "size_t*"), None)
        byte_inputs = {
            codegen._go_param_name(a["param"]): codegen._go_param_name(a["lengthFrom"]["name"])
            for a in shape.get("inputArrays") or []
            if c_type(a.get("element")) == "uint8_t"
            and (a.get("lengthFrom") or {}).get("kind") == "param"}
        # An array of values of a class the shape lists in `inputArrays` is taken as
        # a slice of the class, as a byte array is taken as a []byte: the pointer of
        # each value is gathered into an array of pointers, which the C parameter
        # receives, and the parameter its length comes from is filled with len(). A nil
        # value is a NULL element, which MobilityDB refuses (functions.Pointers)
        class_inputs = {}
        for a in shape.get("inputArrays") or []:
            element = c_type(a.get("element"))
            held = self.class_of_pointer("unsafe.Pointer", element)
            if held and (a.get("lengthFrom") or {}).get("kind") == "param":
                class_inputs[codegen._go_param_name(a["param"])] = (
                    codegen._go_param_name(a["lengthFrom"]["name"]), held)
        null_elements = {codegen._go_param_name(p["name"])
                         for p in f["params"] if p.get("nullableElements")}
        length_of = {length: arr for arr, length in byte_inputs.items()}
        length_of.update({length: arr for arr, (length, _) in class_inputs.items()})
        # An array of scalars or of structures the shape lists in `inputArrays` is
        # taken as a slice, written into the C array the call reads (#array_makers of
        # tools/codegen.py).
        value_inputs = {}
        blocks, block_parts = self.blocks_of(f, c_of)
        in_sig = {n for n, _ in sig.params}
        nullable_arrays = set(shape.get("nullable") or [])
        steps: dict[str, list[tuple[str, bool]]] = {}
        for a in shape.get("inputArrays") or []:
            arr, length = codegen._go_param_name(a["param"]), a.get("lengthFrom") or {}
            if length.get("kind") != "param" or arr in blocks or arr in block_parts:
                continue
            count = codegen._go_param_name(length["name"])
            maker = codegen.ARRAY_MAKERS.get(
                codegen._strip_qualifiers((a.get("element") or {}).get("canonical") or "")[0]
                if not (a.get("element") or {}).get("canonical", "").rstrip().endswith("*") else "")
            if arr not in byte_inputs and arr not in class_inputs and maker and {arr, count} <= in_sig:
                held = (self.class_of_pointer("unsafe.Pointer", f"{a['element']['canonical']} *")
                        if maker[2] == "struct" else None)
                if maker[2] in ("scalar", "written") or held:
                    value_inputs[arr] = (count, maker, held)
            if arr in byte_inputs or arr in class_inputs or arr in value_inputs:
                steps.setdefault(count, []).append((arr, a["param"] in nullable_arrays))
        # The arrays of one count are read in step: the count is the length of the
        # first one MEOS requires, and each other array given holds as many
        # (functions.InStep), as #call_body of MEOS.NET's tools/objectgen.py reads them.
        for count, arrays in steps.items():
            arrays.sort(key=lambda x: x[1])
            length_of[count] = arrays[0][0]
        # An array MEOS answers with its length written through an `int *`
        # out-parameter, as the shape's `arrayReturn` states it (#array_element of
        # tools/codegen.py), travels as a Go slice, as a byte buffer does: the
        # out-parameter leaves the signature, and the flat layer's copy helper
        # (#array_takers) reads the array. A scalar element is converted as a scalar
        # result is (#map_return); a pointer element, or a structure element the
        # helper copies out, is wrapped in the class of its C type
        # (#class_of_pointer). An array of pointers or structures no class wraps
        # stays the flat layer's pointer, save a C string, which is a string
        # (functions.TakeString). An array as long as one the call takes
        # (#counted_input) has the length of that slice.
        array_count = array_take = None
        array_length = "_count"
        element = codegen.array_element(f)
        # The flat layer answers the array as an opaque pointer, or, for an array of a
        # structure it declares a handle for, as that handle (`*functions.STBox`)
        if element is not None and len(sig.returns) == 1 and (
                sig.returns[0] == "unsafe.Pointer" or self.class_of_handle(sig.returns[0])):
            base, stars = codegen._strip_qualifiers(element)
            taker = codegen.ARRAY_TAKERS.get("*" if stars == 1 else base)
            mapped = None
            if base == "char" and stars == 1:
                mapped = "string", "functions.TakeString(_e)"
            elif taker is not None and taker[2] in ("pointer", "struct"):
                held = self.class_of_pointer(
                    "unsafe.Pointer", element if taker[2] == "pointer" else f"{base} *")
                mapped = self.held_element(held, "_e") if held else None
            elif taker is not None:
                mapped = self.map_return(taker[1], "_e")
            if mapped is not None:
                array_count = codegen._go_param_name(shape["arrayReturn"]["lengthFrom"]["name"])
                if codegen.counted_input(f):
                    array_count, array_length = None, f"_n_{array_count}"
                array_take = (taker[0], taker[1], mapped,
                              "_r0" if sig.returns[0] == "unsafe.Pointer" else "_r0.Pointer()")
        prelude = []
        # The arrays MEOS fills are read here rather than handed in, each through a
        # slot of its own, with the count MEOS writes for all of them: they are
        # columns of the rows of a function whose catalog signatures state them
        # (#rows_body), and otherwise results after the array the call answers.
        rows = self.has_rows(f)
        row_slots, row_count = {}, None
        if rows or array_take is not None:
            for a in shape.get("outputArrays") or []:
                row_slots[codegen._go_param_name(a["param"])] = a["param"]
        if rows:
            array_count = array_take = None
            length = ((shape.get("arrayReturn") or {}).get("lengthFrom")
                      or next((a.get("lengthFrom") for a in shape.get("outputArrays") or []
                               if a.get("lengthFrom")), None) or {})
            if length.get("kind") == "param":
                row_count = codegen._go_param_name(length["name"])

        args, decl = [], []
        # The parameters MEOS accepts as NULL, by the Go name the flat layer gives them.
        nullable = {codegen._go_param_name(n)
                    for n in (f.get("shape") or {}).get("nullable") or []}
        # The enumerations taken as their text (#enum_text_of): each is read
        # through its from-string function at the top of the body.
        enum_reads: list[tuple[str, str, str]] = []
        # The lengths read as a 32-bit integer: the local, the length, and the
        # checked reader (functions.Int32Of, functions.Uint32Of).
        narrowed: list[tuple[str, str, str]] = []
        for pname, ptype in params:
            if pname in row_slots:
                prelude.append(f"\tvar _o_{pname} unsafe.Pointer")
                args.append(f"unsafe.Pointer(&_o_{pname})")
                continue
            if rows and pname == row_count:
                prelude.append("\tvar _count int32")
                args.append("unsafe.Pointer(&_count)")
                continue
            if pname == length_out:
                prelude.append("\tvar _size uint64")
                args.append("unsafe.Pointer(&_size)")
                continue
            if pname == array_count:
                prelude.append("\tvar _count int32")
                args.append("unsafe.Pointer(&_count)")
                continue
            if pname in byte_inputs:
                local = f"_p_{pname}"
                prelude.append(f"\tvar {local} unsafe.Pointer\n"
                               f"\tif len({ident(pname)}) > 0 {{\n"
                               f"\t\t{local} = unsafe.Pointer(&{ident(pname)}[0])\n\t}}")
                decl.append(f"{ident(pname)} []byte")
                args.append(local)
                continue
            if pname in class_inputs and class_inputs[pname][1] == "Text":
                # An array of texts is a []string, as a `text *` alone is a string:
                # each is made a text (functions.MakeTexts) and freed after the call.
                # An array whose elements the catalog states may be NULL (`nullableElements`)
                # is a []*string, as a string MEOS accepts as NULL is a *string.
                local, ptrs = f"_p_{pname}", f"_ptrs_{pname}"
                made, elem = (("MakeNullableTexts", "*string") if pname in null_elements
                              else ("MakeTexts", "string"))
                prelude.append(f"\t{ptrs}, _free_{pname} := functions.{made}({ident(pname)})\n"
                               f"\tdefer _free_{pname}()\n"
                               f"\tvar {local} unsafe.Pointer\n"
                               f"\tif len({ptrs}) > 0 {{\n"
                               f"\t\t{local} = unsafe.Pointer(&{ptrs}[0])\n\t}}")
                decl.append(f"{ident(pname)} []{elem}")
                args.append(local)
                continue
            if pname in class_inputs:
                local, ptrs, held = f"_p_{pname}", f"_ptrs_{pname}", class_inputs[pname][1]
                prelude.append(f"\t{ptrs}, _err := functions.Pointers({ident(pname)})\n"
                               f"\tif _err != nil {{\n\t\t@FAILED@\n\t}}\n"
                               f"\tvar {local} unsafe.Pointer\n"
                               f"\tif len({ptrs}) > 0 {{\n"
                               f"\t\t{local} = unsafe.Pointer(&{ptrs}[0])\n\t}}")
                decl.append(f"{ident(pname)} []*{held}")
                args.append(local)
                continue
            if pname in blocks:
                b = blocks[pname]
                nulls = f"_nulls_{pname}" if b["nulls"] else "_"
                prelude.append(
                    f"\t_elems_{pname}, {nulls}, _height_{pname}, _width_{pname}, _err := "
                    f"functions.Block(\"{ident(pname)}\", {ident(pname)}, {b['null']}, "
                    f"{'true' if pname in nullable else 'false'})\n"
                    f"\tif _err != nil {{\n\t\t@FAILED@\n\t}}\n"
                    f"\t_p_{pname}, _free_{pname} := functions.{b['maker']}(_elems_{pname})\n"
                    f"\tdefer _free_{pname}()")
                if b["nulls"]:
                    prelude.append(
                        f"\t_p_{b['nulls']}, _free_{b['nulls']} := functions.MakeBoolArray({nulls})\n"
                        f"\tdefer _free_{b['nulls']}()")
                decl.append(f"{ident(pname)} [][]*{b['element']}")
                args.append(f"_p_{pname}")
                continue
            if pname in block_parts:
                args.append(block_parts[pname])
                continue
            if pname in value_inputs:
                _, (maker, elem, kind), held = value_inputs[pname]
                if kind == "written":
                    elem = f"functions.{elem}"
                local, given = f"_p_{pname}", ident(pname)
                if kind == "struct":
                    given = f"_ptrs_{pname}"
                    prelude.append(f"\t{given}, _err := functions.Pointers({ident(pname)})\n"
                                   f"\tif _err != nil {{\n\t\t@FAILED@\n\t}}")
                prelude.append(f"\t{local}, _free_{pname} := functions.{maker}({given})\n"
                               f"\tdefer _free_{pname}()")
                decl.append(f"{ident(pname)} []{'*' + held if held else elem}")
                handle = self.handle_of.get(self.struct_of.get(ptype, "")) if held else None
                args.append(f"functions.{handle}FromPointer({local})" if handle else local)
                continue
            if pname in length_of:
                # A length crossing as a 32-bit Go integer is read through
                # functions.Int32Of or functions.Uint32Of, as a dispatching operator
                # reads its operand (#operator_methods), so a slice longer than the
                # integer counts fails
                if ptype in ("int", "int32", "uint32"):
                    local = f"_n_{pname}"
                    narrowed.append((local, f"len({ident(length_of[pname])})",
                                     "Uint32Of" if ptype == "uint32" else "Int32Of"))
                    args.append(f"int({local})" if ptype == "int" else local)
                else:
                    args.append(f"{self.qualify(ptype)}(len({ident(length_of[pname])}))")
                continue
            reader = self.enum_text_of(c_of.get(pname))
            if reader:
                local = f"_e_{pname}"
                decl.append(f"{ident(pname)} string")
                args.append(local)
                enum_reads.append((local, reader, ident(pname)))
                continue
            mapped = self.map_param(ptype, ident(pname), c_of.get(pname))
            if mapped is None:
                self.deferred[cls].append(f"{oo}: parameter {pname} is {ptype}")
                return None
            gotype, expr = mapped
            # A nil class passes NULL through its own Pointer(), and MEOS answers its error
            # for an argument it needs or reads one it accepts as NULL.
            decl.append(f"{ident(pname)} {gotype}")
            args.append(expr)

        if recv is not None and cls in self.byvalue:
            args.insert(recv_at, f"functions.{recv[1]}(x)")
        elif recv is not None:
            handle = self.handle_of.get(self.struct_of.get(recv[1], ""))
            if recv[1] == "unsafe.Pointer":
                # A structure the flat layer passes bare (#class_of_pointer)
                args.insert(recv_at, "x.Pointer()")
            elif handle is None:
                self.deferred[cls].append(f"{oo}: receiver {recv[1]} has no handle")
                return None
            else:
                args.insert(recv_at, f"functions.{handle}FromPointer(x.Pointer())")

        name = pascal(oo) if recv is not None else cls + pascal(oo)
        # A method may not share the name of the struct its class embeds, the
        # field Go gives that parent (JsonbSet embeds Set, and jsonbset_set reads
        # `set`), so such a method takes the name of its SQL function, which
        # carries the type as the SQL dialect writes it (jsonbsetSet), spelled as
        # #pascal spells every method.
        if recv is not None and name == self.m.parent.get(cls):
            name = pascal(f.get("sqlfn") or cls[:1].lower() + cls[1:] + name)

        # THE OUT-PARAMETER FOLD, and the shape is the repository's own: MEOS answers
        # a bool saying whether the values are there and writes them out, so the
        # wrapper returns (found, values..., error) and the method answers (values...,
        # ok, error) -- absence is an optional result, never an error.  A cursor's
        # next entry is one: rtree_nn_cursor_next writes an id and a distance.
        folded = (len(sig.returns) >= 2 and sig.returns[0] == "bool"
                  and c_type(f["returnType"]).replace("const ", "").strip() == "bool")

        rets, body = [], list(prelude)
        call = f"functions.{sig.go_name}({', '.join(args)})"
        answers_bytes = (length_out is not None and sig.returns == ["unsafe.Pointer"]
                         and c_type(f["returnType"]).replace("const ", "").replace(" ", "")
                         == "uint8_t*")

        # The Go value of each argument: the receiver is x.
        c_names = [p["name"] for p in f.get("params") or []]
        def go_value(n: str) -> str:
            i = c_names.index(n)
            return "x" if recv is not None and i == recv_at else ident(codegen._go_param_name(n))
        # A structure no class wraps (`SpanStats *`) is a bare pointer the caller
        # holds, with no handle to give up.
        bare = {ident(n) for n, t in params if t == "unsafe.Pointer"
                and self.class_of_pointer(t, c_of.get(n)) is None}
        taken = [v for v in map(go_value, self.taken_params(f)) if v not in bare]
        kept = [go_value(n) for n in self.borrowed_params(f)]
        give_up = self.give_up(f, go_value, taken) if taken else None

        if rows:
            if taken or kept:
                self.deferred[cls].append(
                    f"{oo}: {fname} takes or keeps an argument and its answer is read beside others")
                return None
            got = self.rows_body(cls, entry, f, sig, call, recv_at if recv is not None else -1,
                                 row_slots, row_count)
            if got is None:
                return None
            rets, lines = got
            body.extend(lines)
        elif not sig.returns and give_up:
            body.append(f"\tif _err := {call}; _err != nil {{\n\t\treturn _err\n\t}}")
            body.append(give_up)
            body.append("\treturn nil")
        elif not sig.returns:
            body.append(f"\treturn {call}")
        elif (taken or kept) and (array_take is not None or answers_bytes or folded
                                  or len(sig.returns) != 1):
            self.deferred[cls].append(
                f"{oo}: {fname} takes or keeps an argument and its answer is read beside others")
            return None
        elif array_take is not None:
            taker, taken, (gotype, expr), array = array_take
            rets = [f"[]{gotype}"]
            lines = [f"\t_elems := functions.{taker}({array}, {array_length})"]
            outs = ["_elems"]
            if expr != "_e" or gotype != taken:
                lines.append(f"\t_out := make([]{gotype}, len(_elems))\n"
                             f"\tfor _i, _e := range _elems {{\n\t\t_out[_i] = {expr}\n\t}}")
                outs = ["_out"]
            # The arrays MEOS fills beside the one it answers follow it
            c_params = {p["name"]: p for p in f.get("params") or []}
            for go_name, c_name in row_slots.items():
                got = self.filled_array(cls, oo, c_params[c_name], go_name)
                if got is None:
                    return None
                lines.append(got[0])
                at = f"_a_{go_name}"
                if got[2] != "_e":
                    lines.append(f"\t_l_{go_name} := make([]{got[1]}, len({at}))\n"
                                 f"\tfor _i, _e := range {at} {{\n\t\t_l_{go_name}[_i] = {got[2]}\n\t}}")
                    at = f"_l_{go_name}"
                rets.append(f"[]{got[1]}")
                outs.append(at)
            flags = {(s.get("arrayShape") or {}).get("nulls")
                     for s in f.get("sqlSignatures") or []} - {None}
            if flags and [*row_slots.values()] == [*flags]:
                # The filled array flags the absent elements of the answered one (the
                # nodata pixels of dumpValues), so the element is a pointer, nil where it
                # is flagged, as an absent value of a block a method takes is.
                value, flag = outs
                lines.append(f"\t_vals := make([]*{gotype}, len({value}))\n"
                             f"\tfor _i := range {value} {{\n"
                             f"\t\tif _i >= len({flag}) || !{flag}[_i] {{\n"
                             f"\t\t\t_vals[_i] = &{value}[_i]\n\t\t}}\n\t}}")
                rets, outs = [f"[]*{gotype}"], ["_vals"]
            record = None
            if entry.get("record"):
                names = ["", *row_slots.values()]
                record = self.record_of(entry, f, dict(zip(names, zip(rets, outs))))
                rets, outs = [record[0]], [record[1]]
            body.append(f"\t_r0, _err := {call}")
            failed = f"{record[0]}{{}}, " if record else "nil, " * len(rets)
            body.append(f"\tif _err != nil {{\n\t\treturn {failed}_err\n\t}}")
            body += lines
            body.append(f"\treturn {', '.join(outs)}, nil")
        elif answers_bytes:
            rets = ["[]byte"]
            body.append(f"\t_r0, _err := {call}")
            body.append("\tif _err != nil {\n\t\treturn nil, _err\n\t}")
            body.append("\treturn functions.TakeBytes(_r0, _size), nil")
        elif folded:
            values = ["_value"] if len(sig.returns) == 2 else [
                f"_value{i}" for i in range(1, len(sig.returns))]
            # A value written through `T **` is the `T *` a function returning one answers
            written = [c_type(p).removesuffix("*").strip() for p in f["params"]
                       if p["name"] in (shape.get("outParams") or [])]
            if len(written) != len(values):
                raise ValueError(f"{fname}: {len(written)} parameters are written and "
                                 f"{len(values)} values are read")
            exprs = []
            for rt, v, ctype in zip(sig.returns[1:], values, written):
                mapped = self.map_return(rt, v, ctype)
                if mapped is None:
                    self.deferred[cls].append(f"{oo}: result {rt}")
                    return None
                rets.append(mapped[0])
                exprs.append(mapped[1])
            record = self.answered_record(entry, f, list(zip(rets, exprs)))
            if record:
                rets, exprs = [record[0]], [record[1]]
            zeros = f"{record[0]}{{}}" if record else ", ".join(zero(t) for t in rets)
            rets.append("bool")
            body.append(f"\t_found, {', '.join(values)}, _err := {call}")
            body.append(f"\tif _err != nil {{\n\t\treturn {zeros}, false, _err\n\t}}")
            body.append(f"\tif !_found {{\n\t\treturn {zeros}, false, nil\n\t}}")
            body.append(f"\treturn {', '.join(exprs)}, true, nil")
        else:
            names = [f"_r{i}" for i in range(len(sig.returns))]
            outs = []
            for i, rt in enumerate(sig.returns):
                mapped = self.map_return(rt, names[i], ret_c if i == 0 else None)
                if mapped is None:
                    self.deferred[cls].append(f"{oo}: result {rt}")
                    return None
                rets.append(mapped[0])
                outs.append(mapped[1])
            # A result MEOS keeps (`ownership` borrowed) is a value no handle of
            # this layer releases, so a member answering one as a class stays in
            # the flat layer.
            if f.get("ownership") == "borrowed" and "FromPointer(" in outs[0]:
                self.deferred[cls].append(f"{oo}: {fname} answers a value MEOS keeps")
                return None
            # A scalar result the catalog's `shape.noAnswerTest` states answers
            # nothing when `result <op> value` holds (the -1 of a three-valued
            # predicate, SRID_INVALID of a schema), so the method answers
            # (value, ok, error) as the out-parameter fold does: ok is false when
            # the test holds, and absence is an optional result, never an error.
            test = shape.get("noAnswerTest")
            optional = test is not None and len(rets) == 1 and zero(rets[0]) == "0"
            if optional:
                body.append(f"\t_r0, _err := {call}")
                body.append(f"\tif _err != nil {{\n\t\treturn 0, false, _err\n\t}}")
                if give_up:
                    body.append(give_up)
                body.append(f"\tif _r0 {test['op']} {test['value']} {{\n"
                            f"\t\treturn 0, false, nil\n\t}}")
                body.append(f"\treturn {outs[0]}, true, nil")
                rets.append("bool")
            else:
                record = self.answered_record(entry, f, list(zip(rets[1:], outs[1:])), (rets[0], outs[0]))
                if record:
                    rets, outs = [record[0]], [record[1]]
                body.append(f"\t{', '.join(names)}, _err := {call}")
                body.append("\tif _err != nil {\n\t\treturn "
                            + (f"{record[0]}{{}}" if record else ", ".join(zero(r) for r in rets))
                            + ", _err\n\t}")
            if not optional and (taken or kept):
                # The answer reads the borrowed arguments until it is released, so
                # its handle keeps theirs (#keepAlive); the arguments the call
                # takes are its after it, so their handles give them up (#giveUp).
                body.append(f"\t_res := {outs[0]}")
                if kept:
                    body.append(f"\tif _res != nil {{\n\t\tkeepAlive(_res, {', '.join(kept)})\n\t}}")
                if give_up:
                    body.append(give_up)
                body.append("\treturn _res, nil")
            elif not optional:
                body.append(f"\treturn {', '.join(outs)}, nil")

        result = f"({', '.join(rets + ['error'])})" if rets else "error"
        # An enumeration taken as text is read before the call; a text MEOS does
        # not name fails the method as any MEOS error does.
        failed = (f"return {', '.join(zero(r) for r in rets)}, _err" if rets else "return _err")
        body[len(prelude):len(prelude)] = [
            f"\t{local}, _err := functions.{reader}({name})\n"
            f"\tif _err != nil {{\n\t\t{failed}\n\t}}"
            for local, reader, name in enum_reads]
        body[len(prelude):len(prelude)] = [
            f"\t{local}, _err := functions.{reader}({length}, \"{length} of {name}\")\n"
            f"\tif _err != nil {{\n\t\t{failed}\n\t}}"
            for local, length, reader in narrowed]
        checks = []
        for arrays in steps.values():
            first = ident(arrays[0][0])
            for other, optional_ in arrays[1:]:
                o = ident(other)
                test = (f'if _err := functions.InStep("{first}", len({first}), "{o}", len({o})); '
                        f"_err != nil {{\n\t\t{failed}\n\t}}")
                checks.append(f"\tif {o} != nil {{\n\t\t" + test.replace("\n", "\n\t") + "\n\t}"
                              if optional_ else "\t" + test)
        body[0:0] = checks
        body = [line.replace("@FAILED@", failed) for line in body]
        head = (f"func ({self.receiver(cls)}) {name}({', '.join(decl)}) {result} {{"
                if recv is not None else
                f"func {name}({', '.join(decl)}) {result} {{")
        self.emitted += 1
        # What #portable_methods and #string_method call it by.
        self.last = Emitted(fname, name, decl, [d.split(" ", 1)[0] for d in decl],
                            result, recv is not None)
        return f"// {name} is MEOS {fname}.\n{head}\n" + "\n".join(body) + "\n}\n"

    # -- rows ---------------------------------------------------------------

    def answered_record(self, entry: dict, f: dict, written: list[tuple[str, str]],
                        result: tuple[str, str] | None = None) -> tuple[str, str] | None:
        """`(type, expression)` of the record holding the values a member answers
        together, as the catalog states it (`methods[].record`,
        `objectModel.records`): each field is the value MEOS writes through the
        parameter it names, or the function's own result. `written` gives the Go type
        and expression of each value written, in the order of its parameters, and
        `result` those of the result. None for a member the catalog names no record
        of."""
        stated = entry.get("record")
        if not stated:
            return None
        outs = [p["name"] for p in f["params"]
                if p["name"] in ((f.get("shape") or {}).get("outParams") or [])]
        if len(outs) != len(written):
            raise ValueError(f"{f['name']}: {len(outs)} parameters are written and "
                             f"{len(written)} values are read")
        return self.record_of(entry, f, {**dict(zip(outs, written)), "": result})

    def record_of(self, entry: dict, f: dict, values: dict) -> tuple[str, str]:
        """`(type, expression)` of the record the catalog states for a member, as
        #answered_record answers it, `values` giving the Go type and expression of
        each field by the parameter MEOS writes it through, the result under ""."""
        stated = entry["record"]
        rec, fields, exprs = stated["name"], [], []
        for field in stated["fields"]:
            value = values.get("" if field.get("result") else field["param"])
            if value is None:
                raise ValueError(f"{f['name']}: no value answers the field {field['name']} of {rec}")
            fields.append((pascal(field["name"]), value[0]))
            exprs.append(value[1])
        if self.records.setdefault(rec, (fields, f["name"]))[0] != fields:
            raise ValueError(f"{f['name']}: the record {rec} has other fields elsewhere")
        self.record_docs[rec] = self.m.om["records"][rec]["doc"]
        return rec, f"{rec}{{" + ", ".join(f"{n}: {e}" for (n, _), e in zip(fields, exprs)) + "}"

    # The Go width a scalar field of a structure is read at, by its C type: C's
    # `int` is 32 bits where Go's is the word, so a field is read at its own width
    # and converted to the type the flat layer gives it (#codegen.TYPE_MAP).
    FIELD_WIDTH = {"int": "int32", "int32_t": "int32", "uint32_t": "uint32", "int64_t": "int64",
                   "uint64_t": "uint64", "double": "float64", "float": "float32", "bool": "bool",
                   "int16_t": "int16", "uint8_t": "uint8"}

    def has_rows(self, f: dict) -> bool:
        """Whether a signature of the function states the columns of the rows it answers."""
        return any(s.get("columns") for s in f.get("sqlSignatures") or [])

    @staticmethod
    def sql_fn(f: dict, sig: dict) -> str:
        """The SQL name of the function a signature of f states."""
        return sig.get("sqlName") or f.get("sqlfn") or ""

    def at_or_above(self, above: str, cls: str) -> bool:
        """Whether `above` is the class or one of its ancestors."""
        return above == cls or above in self.m.ancestors(cls)

    def column_class(self, types: list[str]) -> str | None:
        """The nearest class above the classes of a column's SQL types over the
        signatures (`tint` and `tfloat` give TNumber), or None when one of them has
        no class, as #column_class of PyMEOS's tools/oo_codegen/classgen.py reads it."""
        common = None
        for t in types:
            c = self.sql_class.get(t)
            if c is None:
                return None
            common = c if common is None else next(
                (a for a in [common, *self.m.ancestors(common)] if self.at_or_above(a, c)), None)
            if common is None:
                return None
        return common

    def row_signatures(self, f: dict, name: str, receiver: int, cls: str) -> list[dict]:
        """The signatures stating the rows a member of the class answers: those over
        the class, a class above it or a class below it, or every one when none is
        over a type of a class (a raster); of these, when they are of several SQL
        functions (`valueCount` and `valuePercent` over `raster_value_count`), those of
        the SQL function the member is named as."""
        sigs = f.get("sqlSignatures") or []

        def over(s: dict) -> str | None:
            args = s.get("args") or []
            return self.sql_class.get(args[receiver]) if 0 <= receiver < len(args) else None

        classed = any(over(s) for s in sigs)
        out = [s for s in sigs if s.get("columns") and (
            receiver < 0 or not classed
            or (over(s) and (self.at_or_above(cls, over(s)) or self.at_or_above(over(s), cls))))]
        if len({self.sql_fn(f, s) for s in out}) > 1:
            out = [s for s in out if self.sql_fn(f, s) == name]
        return out

    def row_name(self, f: dict, sig: dict) -> str:
        """The name of the record a row of the signature is: its SQL type (`ret`), each
        word spelled as the class of that name spells it (`int_tstzspanset` is
        IntTsTzSpanSet), else the SQL name of the function when the type is `record`
        (`jsonbEach` is JsonbEach)."""
        ret = sig.get("ret") or "record"
        if ret == "record":
            n = self.sql_fn(f, sig)
            return n[:1].upper() + n[1:]
        # A type the catalog states a structure of is spelled as the structure is
        # (`geomval` is GeomVal), as MEOS.NET and MEOS.js name that record.
        struct = next((x["name"] for x in self.m.idl.get("structs") or [] if x["name"].lower() == ret), None)
        if struct:
            return struct
        spelled = {c.lower(): c for c in [*self.m.om["classes"], *self.m.om["lattice"]]}
        return "".join(spelled.get(w, w[:1].upper() + w[1:]) for w in ret.split("_"))

    def row_element(self, element: str, at: str) -> tuple[str, str, str | None] | None:
        """(Go type, expression, class) of an element of C type `element` of an array
        a taker of the flat layer read into `at` (#codegen.array_takers): a scalar
        converted as a scalar result is, a pointer or a structure wrapped in the class
        of its C type, or, for a structure no class wraps, its block, whose fields
        #row_field reads (class None, type the structure's name)."""
        base, stars = codegen._strip_qualifiers(element)
        taker = codegen.ARRAY_TAKERS.get("*" if stars == 1 else base)
        if taker is None:
            return None
        if taker[2] in ("pointer", "struct"):
            held = self.class_of_pointer("unsafe.Pointer", element if taker[2] == "pointer" else f"{base} *")
            if held:
                return (*self.held_element(held, at), None if held == "Text" else held)
            if taker[2] == "struct":
                return base, at, None
            return None
        mapped = self.map_return(taker[1], at, base)
        return (mapped[0], mapped[1], None) if mapped else None

    @staticmethod
    def held_element(held: str, at: str) -> tuple[str, str]:
        """(Go type, expression) of an element at `at` of an array MEOS answers whose
        C type the class `held` wraps: a text is a string, as the flat layer answers
        a `text *` alone (TYPE_MAP of tools/codegen.py), read and freed by
        functions.TakeText; every other element is wrapped in its class."""
        if held == "Text":
            return "string", f"functions.TakeText({at})"
        return f"*{held}", f"{held}FromPointer({at})"

    def row_field(self, struct: str, field: str, at: str) -> tuple[str, str] | None:
        """(Go type, expression) of a field of a structure block at `at`, read at the
        offset the catalog states (`structs[].fields[].offset_bits`): a scalar at its
        own width, a pointer wrapped in the class of its C type, as MEOS.js's
        codegen/ObjectGenerator.ts reads a value struct through a DataView."""
        s = next((x for x in self.m.idl.get("structs") or [] if x["name"] == struct), None)
        fld = next((x for x in (s or {}).get("fields") or [] if x["name"] == field), None)
        if fld is None or fld.get("offset_bits", 0) % 8:
            return None
        where = f"unsafe.Add({at}, {fld['offset_bits'] // 8})"
        ctype = (fld.get("canonical") or "").replace("const ", "").strip()
        held = self.class_of_pointer("unsafe.Pointer", ctype)
        if held:
            return f"*{held}", f"{held}FromPointer(*(*unsafe.Pointer)({where}))"
        width = self.FIELD_WIDTH.get(ctype)
        scalar = codegen.TYPE_MAP.get(ctype)
        if width is None or scalar is None:
            return None
        read = f"*(*{width})({where})"
        return scalar.go_type, read if scalar.go_type == width else f"{scalar.go_type}({read})"

    def filled_array(self, cls: str, oo: str, param: dict, go_name: str) -> tuple[str, str, str] | None:
        """(line reading it, Go type, expression) of the elements of an array MEOS
        fills through the slot `_o_<go_name>` of the out-parameter `param`, read into
        `_a_<go_name>`, each element at `_e` (#row_element)."""
        ptype, c_name = param.get("canonical") or "", param.get("name")
        elem = ptype.replace("const ", "").strip()
        if not elem.endswith("**"):
            self.deferred[cls].append(f"{oo}: out-parameter {c_name} is {ptype}")
            return None
        # `TYPE **bins` points at the slot of an array of TYPE: `int64_t **values`
        # at one of int64_t, `Jsonb ***values` at one of Jsonb *.
        elem = elem[:-2].strip()
        got = self.row_element(elem, "_e")
        if got is None or got[2] is None and got[1] == "_e" and got[0] not in self.scalars:
            self.deferred[cls].append(f"{oo}: out-parameter {c_name} is an array of {elem}")
            return None
        base, stars = codegen._strip_qualifiers(elem)
        taker = codegen.ARRAY_TAKERS["*" if stars == 1 else base][0]
        return f"\t_a_{go_name} := functions.{taker}(_o_{go_name}, _count)", got[0], got[1]

    def rows_body(self, cls: str, entry: dict, f: dict, sig, call: str, receiver: int,
                  slots: dict, count: str | None) -> tuple[list[str], list[str]] | None:
        """(results, body) of a member answering the rows of a function, as the
        catalog's signatures over the class state them (`sqlSignatures[].columns`): a
        slice of records, one a row, or the record of the one row a signature not
        `retSet` answers with whether there is one, as every binding answers them,
        #rows of PyMEOS's tools/oo_codegen/classgen.py among them. The record is named
        as #row_name names it, its fields the columns, in their order, each read as
        the catalog states its source (`from`): the row's number (`ordinal`); an
        element of the array MEOS answers, a field of it (`field`), a value of a group
        of its elements (`element`, `offset`); the value answered beside the arrays
        MEOS fills; an element of one of these, or the whole of it for the one row of
        a function answering one. A value is wrapped in the class of its column. A
        member over a class whose signatures name several records goes to the classes
        below it, each answering the record its own signatures name."""
        oo, fname = entry["ooName"], f["name"]
        handed = entry in self.handed.get(cls, [])
        if handed and receiver < 0:
            # A member handed down is a member of the classes whose values it is
            # called on; a template subtype below Temporal is none of them.
            return None
        sigs = self.row_signatures(f, oo, receiver, cls)
        names = sorted({self.row_name(f, s) for s in sigs})
        if len(names) > 1:
            below = [c for c in self.m.classes() if self.m.parent.get(c) == cls]
            for c in below:
                self.handed[c].append(entry)
            if not below:
                self.deferred[cls].append(f"{oo}: {fname} answers the rows of {', '.join(names)}")
            return None
        if not names:
            if not handed:
                self.deferred[cls].append(f"{oo}: no signature of {fname} states its rows")
            return None
        rec = names[0]
        if rec in self.m.classes():
            self.deferred[cls].append(f"{oo}: the record {rec} of {fname} is the name of a class")
            return None
        row = sigs[0]
        ret_set = bool(row.get("retSet"))
        shape = f.get("shape") or {}
        params = {p["name"]: p for p in f.get("params") or []}
        if count is None or len(sig.returns) != 1:
            self.deferred[cls].append(f"{oo}: {fname} answers rows of no count this layer reads")
            return None

        # The pieces the rows are read off, by the source a column names: the array
        # MEOS answers or the value it answers beside the arrays it fills, then each
        # array it fills, each read once into a slice.
        lines = []
        pieces: dict[str, tuple[str, str, str | None, bool]] = {}
        element = codegen.array_element(f)
        if shape.get("arrayReturn"):
            if element is None:
                self.deferred[cls].append(f"{oo}: {fname} answers an array of no element this layer reads")
                return None
            got = self.row_element(element, "_e")
            if got is None:
                self.deferred[cls].append(f"{oo}: {fname} answers an array of {element}")
                return None
            base, stars = codegen._strip_qualifiers(element)
            taker = codegen.ARRAY_TAKERS["*" if stars == 1 else base][0]
            array = "_r0" if sig.returns[0] == "unsafe.Pointer" else "_r0.Pointer()"
            lines.append(f"\t_a_return := functions.{taker}({array}, _count)")
            pieces["return"] = ("_a_return", got[0], got[1], True)
            struct_return = got[2] is None and got[1] == "_e" and got[0] == base
        else:
            mapped = self.map_return(sig.returns[0], "_r0", c_type(f.get("returnType")))
            if mapped is None:
                self.deferred[cls].append(f"{oo}: result {sig.returns[0]}")
                return None
            pieces["return"] = ("_res", mapped[0], mapped[1], False)
            struct_return = False
        for go_name, c_name in slots.items():
            got = self.filled_array(cls, oo, params.get(c_name) or {}, go_name)
            if got is None:
                return None
            lines.append(got[0])
            pieces[c_name] = (f"_a_{go_name}", got[1], got[2], True)

        fields, exprs = [], []
        group = (shape.get("arrayReturn") or {}).get("groupSize")
        for k, col in enumerate(row["columns"]):
            types = []
            for s in sigs:
                other = (s.get("columns") or [])[k] if k < len(s.get("columns") or []) else {}
                if other.get("name") != col["name"] or other.get("from") != col["from"]:
                    self.deferred[cls].append(f"{oo}: the columns of {rec} differ between its signatures")
                    return None
                types.append(other.get("type"))
            src = col["from"]
            if src == "ordinal":
                fields.append((pascal(col["name"]), "int"))
                exprs.append("_i + 1" if ret_set else "1")
                continue
            piece = pieces.get(src)
            if piece is None:
                self.deferred[cls].append(f"{oo}: column {col['name']} of {rec} from {fname}")
                return None
            at, gotype, expr, array = piece
            if not array:
                if ret_set:
                    self.deferred[cls].append(f"{oo}: column {col['name']} of {rec} from {fname}")
                    return None
                fields.append((pascal(col["name"]), gotype))
                exprs.append(at)
                lines_value = (at, expr)
                continue
            if "field" in col:
                got = self.row_field(gotype, col["field"], f"{at}[_i]") if ret_set and struct_return else None
                if got is None:
                    self.deferred[cls].append(f"{oo}: column {col['name']} of {rec} from {fname}")
                    return None
                fields.append((pascal(col["name"]), got[0]))
                exprs.append(got[1])
                continue
            if "element" in col:
                idx = (f"_i*{group} + {col['element']}" if group else None) if ret_set else str(col["element"])
                if idx is None:
                    self.deferred[cls].append(f"{oo}: column {col['name']} of {rec} from {fname}")
                    return None
                one = re.sub(r"\b_e\b", f"{at}[{idx}]", expr)
                if col.get("offset"):
                    one = f"{one} + {col['offset']}"
                fields.append((pascal(col["name"]), gotype))
                exprs.append(one)
                continue
            if not ret_set:
                listed = f"[]{gotype}"
                if expr == "_e":
                    exprs.append(at)
                else:
                    lines.append(f"\t_l_{len(exprs)} := make({listed}, len({at}))\n"
                                 f"\tfor _j, _e := range {at} {{\n\t\t_l_{len(exprs)}[_j] = {expr}\n\t}}")
                    exprs.append(f"_l_{len(exprs)}")
                fields.append((pascal(col["name"]), listed))
                continue
            one = re.sub(r"\b_e\b", f"{at}[_i]", expr)
            narrow = self.column_class(types)
            held = gotype.lstrip("*")
            if (narrow and narrow != held and held in self.m.ancestors(narrow)
                    and narrow not in self.byvalue and one.startswith(f"{held}FromPointer(")):
                one = f"{narrow}FromPointer(" + one[len(held) + len("FromPointer("):]
                gotype = f"*{narrow}"
            fields.append((pascal(col["name"]), gotype))
            exprs.append(one)

        known = self.records.get(rec)
        if known is not None and known[0] != fields:
            self.deferred[cls].append(f"{oo}: the record {rec} has other fields elsewhere")
            return None
        of = self.sql_fn(f, row) if (row.get("ret") or "record") == "record" else row["ret"]
        self.records[rec] = (fields, of)

        make = f"{rec}{{" + ", ".join(f"{n}: {e}" for (n, _), e in zip(fields, exprs)) + "}"
        body = [f"\t_r0, _err := {call}"]
        if ret_set:
            body.append("\tif _err != nil {\n\t\treturn nil, _err\n\t}")
            body += lines
            first = next(p for p in pieces.values() if p[3])[0]
            n = f"len({first}) / {group}" if group and any("element" in c for c in row["columns"]) else f"len({first})"
            body.append(f"\t_rows := make([]{rec}, {n})")
            body.append(f"\tfor _i := range _rows {{\n\t\t_rows[_i] = {make}\n\t}}")
            if struct_return:
                body.append("\tfor _, _e := range _a_return {\n\t\tfunctions.Free(_e)\n\t}")
            body.append("\treturn _rows, nil")
            return [f"[]{rec}"], body
        body.append(f"\tif _err != nil {{\n\t\treturn {rec}{{}}, false, _err\n\t}}")
        if not pieces["return"][3]:
            body.append(f"\tif _r0 == nil {{\n\t\treturn {rec}{{}}, false, nil\n\t}}")
            body.append(f"\t_res := {pieces['return'][2]}")
        body += lines
        need = max((c["element"] for c in row["columns"] if "element" in c), default=None)
        if need is not None:
            body.append(f"\tif len(_a_return) <= {need} {{\n\t\treturn {rec}{{}}, false, nil\n\t}}")
        body.append(f"\treturn {make}, true, nil")
        return [rec, "bool"], body

    def rows_file(self) -> str:
        """The Go source of the records of the rows the members answer, each a row of
        its SQL type, its fields the columns in their order."""
        out = [f"package {PACKAGE}\n"]
        for name, (fields, of) in sorted(self.records.items()):
            # The field types in one column, as gofmt aligns them.
            width = max(len(n) for n, _ in fields)
            doc = self.record_docs.get(name)
            said = f"{doc[0].lower()}{doc[1:]}" if doc else f"a row of {of}."
            out.append(f"// {name} is {said}\ntype {name} struct {{\n"
                       + "".join(f"\t{n.ljust(width)} {t}\n" for n, t in fields) + "}\n")
        return "\n".join(out)

    # The portable spelling of each encoding the catalog's typeEncodings names,
    # the SQL dialect's (asText, asEWKT, asBinary, asHexWKB, asEWKB, asHexEWKB,
    # asMFJSON and their From readers), as #FORMAT_SPELLING of MEOS.NET's
    # tools/objectgen.py spells them.
    FORMAT_SPELLING = {"text": "Text", "ewkt": "EWKT", "wkb": "Binary",
                       "hexwkb": "HexWKB", "ewkb": "EWKB", "hexewkb": "HexEWKB",
                       "mfjson": "MFJSON"}

    def encoding(self, cls: str) -> tuple[dict | None, str | None]:
        """The typeEncodings entry of the class's C type and its SQL type name,
        the MeosType without its T_, lower-cased, as meos_catalog.c names it."""
        enc = self.m.idl.get("typeEncodings", {}).get(self.m.ctype.get(cls))
        mt = self.m.meostype.get(cls)
        return enc, (mt[2:].lower() if mt else None)

    def portable_format(self, function: str) -> tuple[str, str] | None:
        """The verb and spelling of the first format, in #FORMAT_SPELLING's
        order, that typeEncodings reads or writes with the function, for any
        type: ("From", "Text") for tgeompoint_in, which reads the text and the
        EWKT of tgeompoint, and ("As", "Text") for set_out, the text writer of
        every set type."""
        found = set()
        for enc in self.m.idl.get("typeEncodings", {}).values():
            for verb, by_type, by_class in (("As", "writers", "encoders"),
                                            ("From", "readers", "decoders")):
                for e, per_type in (enc.get(by_type) or {}).items():
                    if function in per_type.values():
                        found.add((verb, e))
                for e, fn in (enc.get(by_class) or {}).items():
                    if fn == function:
                        found.add((verb, e))
        for e, spelling in self.FORMAT_SPELLING.items():
            for verb in ("As", "From"):
                if (verb, e) in found:
                    return verb, spelling
        return None

    # The ooNames the object model gives a function by its role, the reader or
    # writer of a type, never by what it reads or writes: the input and output
    # functions (`in`, `out`) and the hex ones of the point cloud types
    # (`hexIn`, `hexOut`).
    ROLE_NAMES = ("in", "out", "hexIn", "hexOut")

    def role_named(self, entry: dict) -> bool:
        """Whether the object model calls an own method by its role (#ROLE_NAMES),
        whoever owns the type it reads or writes."""
        return entry["ooName"] in self.ROLE_NAMES

    def plumbing(self, entry: dict) -> bool:
        """Whether a method called by its role serves no portable format
        (#portable_format), so the object layer leaves it out, as the dialect
        never names it, and its function stays in the flat layer: pose_out
        writes the PostgreSQL wire form, POSE (<hex>, 0.5), which poseFromText
        reads, and geo_out writes the hex EWKB of a geometry, whose text
        geo_as_text writes. One serving a portable format takes its name
        (#take_portable_names)."""
        return self.role_named(entry) and self.portable_format(entry["function"]) is None

    # -- who owns a value: the catalog's `release`, `ownership` and
    # `params[].ownership` (MEOS-API's parser/ownership.py) --------------------

    def catalog_release(self, cls: str) -> str | None:
        """The release the catalog states for a value of the class, read on the C
        type of the class or of its nearest ancestor naming one: the one
        `release` every function answering one value of that type the caller
        owns states (meos_free or a releaser's name), or, of the several that
        families of values state (`tspatial_stats_free` and `geo_stats_free` of
        an NDStats), the `free` member of the class; None where it states none.
        A `shape.arrayReturn` answers views into one block and states none.
        #release_of of MEOS.NET's tools/objectgen.py."""
        if not hasattr(self, "_release_by_ctype"):
            self._release_by_ctype: dict[str, set] = {}
            for f in self.m.functions.values():
                if f.get("ownership") != "caller" or (f.get("shape") or {}).get("arrayReturn"):
                    continue
                c = " ".join(c_type(f["returnType"]).replace("const ", "")
                             .replace("struct ", "").split())
                if not c.endswith(" *") or c.count("*") != 1:
                    continue
                base = c[:-2].strip()
                if base == "void":
                    continue
                if base in TEMPORAL_STRUCTS:
                    base = "Temporal"
                self._release_by_ctype.setdefault(base, set()).add(f.get("release"))
        for c in [cls, *self.m.ancestors(cls)]:
            ct = self.m.ctype.get(c)
            if ct is None:
                continue
            ct = " ".join(ct.replace("struct ", "").split())
            if ct in TEMPORAL_STRUCTS:
                ct = "Temporal"
            stated = self._release_by_ctype.get(ct) or set()
            if len(stated) > 1:
                own = self.m.om["classes"][c].get("methods") or []
                stated = stated & {e["function"] for e in own if e["ooName"] == "free"}
            return next(iter(stated)) if len(stated) == 1 else None
        # A class whose chain names no C type (Value, Box, Collection) holds the
        # values of its subclasses, released as MEOS.NET's base constructor
        # releases them, with meos_free, the release the catalog states for a
        # value MEOS answers in one block.
        return "meos_free"

    def release_function(self, cls: str) -> str | None:
        """The function releasing a value of the class, where the catalog states
        one (meos_free, rtree_free, sptree_free, skiplist_free, a cursor's
        close) and the flat layer wraps it."""
        release = self.catalog_release(cls)
        if release is None:
            return None
        return release if codegen.SIGNATURES.get(release) else None

    def release_of(self, cls: str) -> str:
        """The Go function a handle of the class releases its value with: the
        flat wrapper of the releaser the catalog states (#release_function),
        its receiver converted as #map_param converts a handle; and nil, which
        releases nothing, for a value the catalog states no release of (a struct
        without a body, a value no single function frees)."""
        fn = self.release_function(cls)
        if fn is None:
            return "nil"
        sig = codegen.SIGNATURES[fn]
        ptype = sig.params[0][1]
        handle = self.handle_of.get(self.struct_of.get(ptype, ""))
        arg = f"functions.{handle}FromPointer(p)" if handle else "p"
        return f"func(p unsafe.Pointer) {{ _ = functions.{sig.go_name}({arg}) }}"

    def taken_params(self, f: dict) -> list[str]:
        """The C names of the arguments the call takes (`params[].ownership`
        freed or replaced): their handles give them up after it (#giveUp)."""
        return [p["name"] for p in f.get("params") or []
                if p.get("ownership") in ("freed", "replaced")]

    def give_up(self, f: dict, go_value, taken: list[str]) -> str:
        """The lines giving the taken values up after the call. An argument the
        call takes only where a bool argument is true (`params[].ownershipWhen`
        names it) is given up where it is: elsewhere the caller still holds it."""
        when = {go_value(p["name"]): go_value(p["ownershipWhen"])
                for p in f.get("params") or [] if p.get("ownershipWhen")}
        always = [v for v in taken if v not in when]
        lines = [f"\tgiveUp({', '.join(always)})"] if always else []
        for cond in dict.fromkeys(when[v] for v in taken if v in when):
            values = ", ".join(v for v in taken if when.get(v) == cond)
            lines.append(f"\tif {cond} {{\n\t\tgiveUp({values})\n\t}}")
        return "\n".join(lines)

    def borrowed_params(self, f: dict) -> list[str]:
        """The C names of the arguments the answer reads until it is released
        (`params[].ownership` borrowed): its handle keeps theirs (#keepAlive)."""
        return [p["name"] for p in f.get("params") or [] if p.get("ownership") == "borrowed"]

    def takes_an_array(self, f: dict) -> bool:
        """Whether the call takes the values of an array argument, which are
        values the caller still holds: such a member stays in the flat layer."""
        arrays = {a["param"] for a in (f.get("shape") or {}).get("inputArrays") or []}
        return any(n in arrays for n in self.taken_params(f))

    _HEAD = re.compile(r"^func (?:\((\w+) (\*?)\w+\) )?\w+\((.*)\) .*\{$")

    def keep_alive(self, code: str) -> str:
        """The method with each value it hands MEOS kept alive until it returns.

        A handle releases its value once the collector finds the handle
        unreachable (#own), and a handle is unreachable as soon as its last use
        is past: once a method has read `x.Pointer()`, itself or for each element
        of a slice through functions.Pointers, the collector may run the
        finalizer of x while MEOS still reads the value. So the receiver and every
        parameter holding a handle -- a pointer, a slice of them, or an `any` an
        operator dispatches on -- is kept alive by a deferred runtime.KeepAlive,
        as the runtime package documents for a finalizer guarding a resource a
        call still uses."""
        lines = code.split("\n")
        at = next((i for i, l in enumerate(lines) if l.startswith("func ")), None)
        if at is None or not (".Pointer()" in code or "functions.Pointers(" in code):
            return code
        m = self._HEAD.match(lines[at])
        if m is None:
            return code
        kept = [m.group(1)] if m.group(1) and m.group(2) == "*" else []
        for param in filter(None, (q.strip() for q in m.group(3).split(","))):
            name, _, ptype = param.partition(" ")
            if ptype.startswith(("*", "[]*")) or ptype == "any":
                kept.append(name)
        if not kept:
            return code
        lines[at + 1:at + 1] = [f"\tdefer runtime.KeepAlive({k})" for k in kept]
        return "\n".join(lines)

    def take_portable_names(self, cls: str, methods: list, own: list,
                            entries: list, functions: dict) -> None:
        """Emit each method the object model calls by its role (#role_named)
        under the portable name of the format it serves (#portable_format),
        never under its role: TGeomPointFromText for tgeompoint_in, AsText for
        jsonpath_out, PCPointFromText for pcpoint_hex_in. A method whose
        portable name the class already has is dropped, its function staying
        in the flat layer: jsonb_in beside JsonbFromText, the method of
        jsonb_from_text."""
        taken = {e.name for e in functions.values()} | {e.name for e in own}
        for target, entry in list(zip(own, entries)):
            if not self.role_named(entry):
                continue
            verb, spelling = self.portable_format(target.function)
            name = verb + spelling if target.instance else cls + verb + spelling
            if (verb == "As") != target.instance or name in taken \
                    or (not target.instance and name in self.package_names):
                self.drop_method(cls, methods, own, entries, functions, target)
                continue
            self.take_portable_name(cls, methods, target, verb, spelling, name)
            taken.add(name)

    def drop_method(self, cls: str, methods: list, own: list, entries: list,
                    functions: dict, target: Emitted) -> None:
        """Leave a method out of the object layer, its function staying in the
        flat layer."""
        head = (f"func ({self.receiver(cls)}) {target.name}(" if target.instance else
                f"func {target.name}(")
        i = next(i for i, m in enumerate(methods) if m.split("\n")[1].startswith(head))
        del methods[i]
        j = own.index(target)
        del own[j]
        del entries[j]
        if target.instance:
            functions.pop(target.function, None)
        else:
            self.static_functions.pop(target.function, None)
            self.package_names.discard(target.name)
        self.emitted -= 1

    def take_portable_name(self, cls: str, methods: list, target: Emitted, verb: str,
                           spelling: str, name: str) -> None:
        """Give a method the object model calls by its role the portable name of
        the format it reads or writes, its method keeping its body: a reader
        answers the class it reads, as a portable reader of an ancestor's
        function does, so TGeomPointFromText answers a *TGeomPoint."""
        head = (f"func ({self.receiver(cls)}) {target.name}(" if target.instance else
                f"func {target.name}(")
        i = next(i for i, m in enumerate(methods) if m.split("\n")[1].startswith(head))
        code = methods[i].split("\n", 1)[1].replace(
            head, head.replace(f" {target.name}(", f" {name}("), 1)
        answered = (target.result[2:].split(",", 1)[0]
                    if target.result.startswith("(*") else None)
        if (verb == "From" and answered and answered != cls
                and answered in self.m.ancestors(cls)):
            code = (code.replace(f") {target.result} {{", f") (*{cls}, error) {{", 1)
                    .replace(f"\treturn {answered}FromPointer(", f"\treturn {cls}FromPointer("))
            target.result = f"(*{cls}, error)"
        methods[i] = (f"// {name} is the portable {verb.lower()}{spelling} of "
                      f"MEOS {target.function}.\n{code}")
        if not target.instance:
            self.package_names.discard(target.name)
            self.package_names.add(name)
        target.name = name

    def portable_methods(self, cls: str, own: list, functions: dict) -> list[str]:
        """The portable reader and writer of every encoding typeEncodings gives the
        class's type, as #portable_methods of MEOS.NET's tools/objectgen.py emits
        them: the function of the type's SQL name in readers/writers, else the C
        type's decoders/encoders. Where the class or an ancestor has no method of
        that name, As<Format> forwards to the method behind the writer and
        <Class>From<Format> to the function behind the reader, so
        TGeomPointFromEWKB is TemporalFromBinary, one function under two names as in
        SQL."""
        enc, sqltype = self.encoding(cls)
        if not enc or not sqltype:
            return []
        taken = {e.name for e in own} | {e.name for e in functions.values()}
        out = []
        for e in enc.get("encodings", []):
            spelling = self.FORMAT_SPELLING.get(e)
            if not spelling:
                continue
            for verb, by_type, by_class in (("As", "writers", "encoders"),
                                            ("From", "readers", "decoders")):
                fn = (enc.get(by_type, {}).get(e, {}).get(sqltype)
                      or enc.get(by_class, {}).get(e))
                if not fn:
                    continue
                if verb == "As":
                    target, name = functions.get(fn), verb + spelling
                    call = f"x.{target.name}" if target else None
                else:
                    target, name = self.static_functions.get(fn), cls + verb + spelling
                    call = target.name if target else None
                if target is None or name in taken or name in self.package_names:
                    continue
                result, body = target.result, f"\treturn {call}({', '.join(target.args)})"
                # A reader answers the class it reads: a function returning an
                # ancestor (TemporalFromBinary answers *Temporal) is wrapped in this
                # class, so TGeomPointFromEWKB answers a *TGeomPoint, nil kept nil.
                answered = result[2:].split(",", 1)[0] if result.startswith("(*") else None
                if (verb == "From" and answered and answered != cls
                        and answered in self.m.ancestors(cls)):
                    result = f"(*{cls}, error)"
                    body = (f"\tr, err := {call}({', '.join(target.args)})\n"
                            f"\tif err != nil || r == nil {{\n\t\treturn nil, err\n\t}}\n"
                            f"\treturn Cast[{cls}](r), nil")
                head = (f"func ({self.receiver(cls)}) {name}({', '.join(target.decl)}) {result}"
                        if verb == "As" else
                        f"func {name}({', '.join(target.decl)}) {result}")
                out.append(f"// {name} is the portable {verb.lower()}{spelling} of "
                           f"MEOS {fn}.\n{head} {{\n{body}\n}}\n")
                taken.add(name)
                if verb == "From":
                    self.package_names.add(name)
                self.emitted += 1
        return out

    def text_writer(self, cls: str) -> str | None:
        """The text writer typeEncodings names for the class, as #text_writer of
        MEOS.NET's tools/objectgen.py reads it: the writer of its SQL type, else
        the text encoder of its C type, else, for a C type the catalog keeps out
        of its codecs (text, which MEOS-API counts with the strings), the class's
        own *_out."""
        enc, sqltype = self.encoding(cls)
        if enc is None:
            return next((f for f in self.class_functions.get(cls, {})
                         if f.endswith("_out")), None)
        if sqltype:
            writer = enc.get("writers", {}).get("text", {}).get(sqltype)
            if writer:
                return writer
        return enc.get("encoders", {}).get("text")

    def string_method(self, cls: str, functions: dict) -> list[str]:
        """String over the text writer #text_writer names, the function behind the
        SQL asText of the type (rule 2 of the bindings in the I/O plan, MobilityDB
        #3353): AsText for a spatial value, which writes its points as WKT, and
        Out for the others; a class writing what it inherits emits none. A Go
        String answers no error, so a MEOS error is written as fmt writes a
        failure, %!s(MEOS error: ...), never as an empty string."""
        inherited = self.class_text_writer.get(self.m.parent.get(cls))
        writer = self.text_writer(cls) or inherited
        self.class_text_writer[cls] = writer
        if writer is None or writer == inherited:
            return []
        target = functions.get(writer)
        if target is None or target.result != "(string, error)":
            return []
        args = []
        if target.decl:
            if [d.split(" ", 1)[1] for d in target.decl] != ["int"]:
                return []
            digits = self.default_digits(cls)
            if digits is None:
                return []
            args = [str(digits)]
        return [f"// String is the text MEOS writes this value as, MEOS {writer}.\n"
                f"func ({self.receiver(cls)}) String() string {{\n"
                f"\ts, err := x.{target.name}({', '.join(args)})\n"
                f"\tif err != nil {{\n\t\treturn \"%!s(MEOS error: \" + err.Error() + \")\"\n\t}}\n"
                f"\treturn s\n}}\n"]

    def default_digits(self, cls: str) -> int | None:
        """The digits a text writer takes by default: the text encoding's own,
        else MEOS's OUT_DEFAULT_DECIMAL_DIGITS, as MEOS.NET's ToString reads them."""
        enc, _ = self.encoding(cls)
        aux = {a["name"]: a["default"]
               for a in (enc or {}).get("encoderAux", {}).get("text", [])
               or (enc or {}).get("out_aux", [])}
        if "maxdd" in aux:
            return aux["maxdd"]
        return next((m.get("value") for m in self.m.idl.get("macros", [])
                     if m.get("name") == "OUT_DEFAULT_DECIMAL_DIGITS"), None)

    _METHOD_NAME = re.compile(r"^func (?:\([^)]*\) )?(\w+)\(", re.M)

    def operator_methods(self, cls: str, methods: list) -> list:
        """The operators the object model assigns the class (`classes.<C>.operators`),
        one method per `ooName`, as #operatorMethods of MEOS.js
        codegen/ObjectGenerator.ts emits them. A name with one overload is an
        ordinary method. Go has no overloading, so a name with several is one method
        taking its argument as `any` and calling, by a type switch, the overload
        whose parameter has that Go type, each overload an unexported helper
        (`op_<function>`) built by #method_for. The overloads an ancestor's method of
        the same name calls stay cases of it: Go promotes the ancestor's helpers to
        the class, and a class's method of a name shadows its ancestor's. The
        method answers #common_result of its overloads' results, so every overload is
        a case of it, as every binding without overloading takes them all.
        The overloads are chosen by the operand after the receiver; the arguments
        after it are the method's own parameters, passed to the overload chosen
        (`EDwithin(other, dist, spheroid)`), so a group whose overloads differ in
        them is deferred (#trailing). A group is deferred, naming why, also when its
        name is a method the class or an ancestor declares otherwise, when its
        overloads answer values of no common class, or when two take the same Go
        type.
        An operator the object model makes static (`receiver: none`, an operation
        with no SQL commutator onto its right operand, `sub_float_raster`) takes
        its operands in SQL order and is a function of the class, as #method_for
        builds every static: `Raster.sub(10, r)` of the object model is
        `RasterSub(10, r)`, beside the method `Sub` of its forward overloads."""
        groups: dict[str, list] = {}
        out = []
        for e in (self.m.om["classes"].get(cls) or {}).get("operators") or []:
            if e.get("ooExclude"):
                continue
            if e.get("receiver") == "none":
                code = self.method_for(cls, e, receiver="none")
                if code is not None and not self.last.instance:
                    out.append(code)
                elif code is not None:
                    self.deferred[cls].append(
                        f"{e['ooName']}: static {e['function']} takes a {cls} first")
                continue
            groups.setdefault(e["ooName"], []).append(e)
        taken = set(self._METHOD_NAME.findall("\n".join(methods)))
        for a in self.m.ancestors(cls):
            taken |= self.method_names.get(a, set())
        inherited: dict[str, tuple] = {}
        for a in reversed(self.m.ancestors(cls)):
            inherited.update(self.operator_cases.get(a, {}))
        cases_of_cls = {}
        # A function two names of the object model state (`eLessThan` and its
        # readable name `everLessThan`) has one helper, which the method of each
        # name calls
        helpers: set[str] = set()
        for oo in sorted(groups):
            name = pascal(oo)
            if name in taken or name == self.m.parent.get(cls):
                self.deferred[cls].append(f"{oo}: a method of {cls} or an ancestor is named {name}")
                continue
            built = []
            for e in groups[oo]:
                code = self.method_for(cls, e, receiver=e.get("receiver"))
                if code is not None and self.last.instance:
                    built.append((code, self.last))
                elif code is not None and self.text_first(e):
                    # A `text *` receiver crosses as a Go string, which no handle
                    # holds: the operator is a function of the class taking the
                    # text first (`TextEEqual(txt, temp)`), as the class's other
                    # members on a text are (`TextLower(txt)`), and as #method of
                    # MEOS.js codegen/ObjectGenerator.ts makes an operator on a
                    # text a static of Text
                    out.append(code)
                elif code is not None:
                    self.deferred[cls].append(f"{oo}: {e['function']} takes no {cls} as its receiver")
            if not built:
                continue
            base = inherited.get(name)
            if len(built) == 1 and base is None:
                # One overload: the typed method calls its helper, which a descendant's
                # operator of the same name dispatches to through promotion, where a
                # call of the method itself would reach the descendant's own
                code, em = built[0]
                helper = "op_" + em.function
                if helper not in helpers:
                    helpers.add(helper)
                    out.append(code.replace(f"// {em.name} is MEOS", f"// {helper} is MEOS", 1)
                                   .replace(f") {em.name}(", f") {helper}(", 1))
                call = f"x.{helper}({', '.join(em.args)})"
                out.append(f"// {name} is the operator {oo} of {cls}, MEOS {em.function}.\n"
                           f"func ({self.receiver(cls)}) {name}({', '.join(em.decl)}) "
                           f"{em.result} {{\n\treturn {call}\n}}\n")
                if em.decl:
                    cases_of_cls[name] = (em.result,
                                          {em.decl[0].split(" ", 1)[1]:
                                           (helper, em.result, self.int_operand(em))},
                                          tuple(em.decl[1:]))
                continue
            # The operand the overloads differ by is the first after the receiver;
            # the arguments after it (`dist` and `spheroid` of adwithin_tgeo_geo and
            # adwithin_tgeo_tgeo) are the method's own parameters, passed to the
            # overload the first one's type selects, so their Go types are the same
            # in every overload, an ancestor's included (#trailing)
            if any(not em.decl for _, em in built):
                self.deferred[cls].append(f"{oo}: an overload takes no argument")
                continue
            tails = {self.trailing(em.decl) for _, em in built}
            if base:
                tails.add(self.trailing(list(base[2]) if len(base) > 2 else []))
            if len(tails) != 1:
                self.deferred[cls].append(
                    f"{oo}: its overloads take other arguments after the first")
                continue
            tail = tuple(built[0][1].decl[1:])
            rest = "".join(f", {d.split(' ', 1)[0]}" for d in tail)
            # Go overloads no method, so the operator is one method over every overload,
            # as in every binding without overloading (PyMEOS, MEOS.js): its result is
            # #common_result of its overloads' (a set and a span answer a span set, so
            # Set's Intersection answers a Collection), each answer the value of its own
            # class, which Cast reads back.
            result = self.common_result({em.result for _, em in built}
                                        | ({base[0]} if base else set()))
            if result is None:
                self.deferred[cls].append(
                    f"{oo}: its overloads answer {sorted({em.result for _, em in built})}, "
                    f"of no common class")
                continue
            cases = dict(base[1]) if base else {}
            own_types = [em.decl[0].split(" ", 1)[1] for _, em in built]
            if len(set(own_types)) != len(own_types):
                entry_of = {e["function"]: e for e in groups[oo]}
                built = [self.typed_by_sql(cls, entry_of[em.function], code, em)
                         if own_types.count(t) > 1 else (code, em)
                         for (code, em), t in zip(built, own_types)]
                own_types = [em.decl[0].split(" ", 1)[1] for _, em in built]
            if len(set(own_types)) != len(own_types):
                self.deferred[cls].append(f"{oo}: two overloads take the same Go type")
                continue
            for (code, em), gotype in zip(built, own_types):
                helper = "op_" + em.function
                if helper not in helpers:
                    helpers.add(helper)
                    out.append(code.replace(f"// {em.name} is MEOS", f"// {helper} is MEOS", 1)
                                   .replace(f") {em.name}(", f") {helper}(", 1))
                cases[gotype] = (helper, em.result, self.int_operand(em))
            rets = ([r.strip() for r in result.strip("()").split(",")][:-1]
                    if result.startswith("(") else [])
            fail = ", ".join([zero(r) for r in rets] + [
                f'fmt.Errorf("{name} of {cls} takes no %T", other)'])
            lines = [f"// {name} is the operator {oo} of {cls}: it calls the MEOS function "
                     f"whose second operand has the type of other.",
                     f"func ({self.receiver(cls)}) {name}({', '.join(('other any',) + tail)}) "
                     f"{result} {{",
                     "\tswitch v := other.(type) {"]
            # A Go int reaches a 32-bit C operand (#int_operand) through
            # functions.Int32Of, which refuses a value out of the int32 range with an
            # error naming the operator and the value, never a wrapped one: the case
            # int of an `int` operand, and a case int beside the case int32 of an
            # `int32_t` operand, the type an untyped constant takes in an `any`
            # (Contains(2)). A case int beside the case int64 of an `int64_t`
            # operand passes the int as an int64, which holds every Go int.
            arms = {}
            for gotype, (helper, answered, narrow) in cases.items():
                if narrow is None:
                    arms[gotype] = self.dispatch_arm(gotype, "v", helper, answered, result, rest)
                    continue
                if gotype in ("int32", "int64"):
                    arms[gotype] = self.dispatch_arm(gotype, "v", helper, answered, result, rest)
                    if "int" in cases:
                        continue
                if gotype == "int64":
                    arms["int"] = self.dispatch_arm("int", narrow.format("v"), helper,
                                                    answered, result, rest)
                    continue
                arms["int"] = (
                    f"\tcase int:\n\t\tw, err := functions.Int32Of(v, \"{name} of {cls}\")\n"
                    f"\t\tif err != nil {{\n\t\t\treturn "
                    f"{', '.join([zero(r) for r in rets] + ['err'])}\n\t\t}}\n"
                    + self.dispatch_arm(gotype, narrow.format("w"), helper, answered, result,
                                        rest).split("\n", 1)[1])
            lines += [arms[gotype] for gotype in sorted(arms)]
            lines += ["\t}", f"\treturn {fail}", "}\n"]
            out.append("\n".join(lines))
            cases_of_cls[name] = (result, cases, tail)
        self.operator_cases[cls] = {**inherited, **cases_of_cls}
        self.method_names[cls] = (taken | set(self._METHOD_NAME.findall("\n".join(out)))
                                  ) - set(cases_of_cls) - set(inherited)
        return out

    def text_first(self, entry: dict) -> bool:
        """Whether an operator stands on a `text *` it takes first, which the flat
        layer takes as a Go string (`ever_eq_text_ttext`), as the condition of
        #method of MEOS.js codegen/ObjectGenerator.ts reads its receiver."""
        if entry.get("receiver") == "right":
            return False
        params = (self.m.functions.get(entry["function"]) or {}).get("params") or []
        return bool(params) and c_type(params[0]).replace("const ", "").replace(" ", "") == "text*"

    def typed_by_sql(self, cls: str, entry: dict, code: str, em: Emitted) -> tuple[str, Emitted]:
        """An overload of an operator whose operand has the Go type of another
        overload's (`tintersects_geo_tcbuffer` and `tintersects_geo_trgeometry` both
        take a *Temporal), its operand typed as the class its SQL signatures state,
        as #operandClass of JMEOS's ObjectClassGenerator types such members: the
        class of the SQL type each signature gives at the operand's position, the
        nearest common class when several apply (#column_class), and only a class
        below the class of the C type, which the operand keeps otherwise. The
        signatures read are those over the class, a class above it or a class below
        it, every one when none is (#applicableSignatures). Each MEOS function is then a case of its own, as MEOS.js
        codegen/ObjectGenerator.ts tells the overloads apart by the class of the
        argument (`Geometry.tIntersects(TCBuffer)`)."""
        name, gotype = em.decl[0].split(" ", 1)
        held = self.class_of_handle(gotype) or self.class_of_pointer(gotype, None)
        if held is None:
            return code, em
        recv_at, at = (1, 0) if entry.get("receiver") == "right" else (0, 1)
        f = self.m.functions.get(em.function) or {}
        sigs = [s.get("args") or [] for s in f.get("sqlSignatures") or []]
        sigs = [a for a in sigs if len(a) > max(recv_at, at)]

        def over(args: list) -> bool:
            # A signature over the class, a class above it or a class below it, the
            # test `over` of #row_signatures makes
            c = self.sql_class.get(args[recv_at])
            return bool(c) and (self.at_or_above(cls, c) or self.at_or_above(c, cls))

        types = [a[at] for a in ([a for a in sigs if over(a)] or sigs)]
        typed = self.column_class(types) if types else None
        if typed is None or typed == held or not self.at_or_above(held, typed):
            return code, em
        decl = [f"{name} *{typed}"] + em.decl[1:]
        code = code.replace(f"{name} {gotype}", f"{name} *{typed}", 1)
        return code, Emitted(em.function, em.name, decl, em.args, em.result, em.instance)

    def int_operand(self, em: Emitted) -> str | None:
        """How the one operand of the operator #method_for emitted as `em` is
        passed an int32 when it is a 32-bit C integer the catalog states by its
        canonical (`int` or `int32_t`), as a template over the int32: `int({})`
        for one crossing as a Go int, `{}` for one crossing as a Go int32. An
        int64_t operand crossing as a Go int64 holds every Go int, so its
        template is over the int itself, `int64({})`. None for any other operand,
        a name the catalog keeps for an int32_t or an int64_t width (DateADT,
        TimestampTz) among them."""
        name, gotype = em.decl[0].split(" ", 1)
        if gotype not in ("int", "int32", "int64"):
            return None
        f = self.m.functions.get(em.function) or {}
        c_of = {ident(codegen._go_param_name(p["name"])): c_type(p)
                for p in f.get("params", [])}
        c = c_of.get(name, "").replace("const ", "").strip()
        if gotype == "int64":
            return "int64({})" if c == "int64_t" else None
        if c not in ("int", "int32_t"):
            return None
        return "{}" if gotype == "int32" else "int({})"

    @staticmethod
    def trailing(decl: list) -> tuple:
        """The Go types of the parameters an overload of an operator takes after the
        operand it is chosen by, which every overload of a dispatching operator
        shares (#operator_methods), as #method of MEOS.js
        codegen/ObjectGenerator.ts passes each argument after the first to the
        overload the arguments' types choose."""
        return tuple(d.split(" ", 1)[1] for d in decl[1:])

    @staticmethod
    def dispatch_arm(gotype: str, var: str, helper: str, answered: str, result: str,
                     rest: str = "") -> str:
        """The case of a dispatching operator calling `helper` on `var` and the
        arguments after it (`rest`, each led by its comma), its answer stated as the
        operator's `result`."""
        if answered == result:
            return f"\tcase {gotype}:\n\t\treturn x.{helper}({var}{rest})"
        if result.endswith(", bool, error)"):
            return (f"\tcase {gotype}:\n\t\tr, err := x.{helper}({var}{rest})\n"
                    f"\t\treturn r, err == nil, err")
        common = result[2:].split(",", 1)[0]
        return (f"\tcase {gotype}:\n\t\tr, err := x.{helper}({var}{rest})\n"
                f"\t\tif err != nil || r == nil {{\n\t\t\treturn nil, err\n\t\t}}\n"
                f"\t\treturn Cast[{common}](r), nil")

    def common_result(self, results: set) -> str | None:
        """The result of an operator whose overloads answer `results`, as
        #operatorMethods of MEOS.js codegen/ObjectGenerator.ts joins its overloads'
        results into one union: their one result, else, Go stating no union, when
        each answers a value of a class, `(*C, error)` with C the nearest class every
        one of them descends from by #ancestors (SpanSet and Set answer a
        Collection), else None."""
        if len(results) == 1:
            return next(iter(results))
        # A scalar some overloads answer as optional (`shape.noAnswerTest`,
        # #method_for) and others answer always is the optional of that scalar:
        # every answer is then stated as (value, ok, error), an overload that
        # always answers saying ok
        optional = {r.replace(", bool, error)", ", error)") for r in results}
        if (len(optional) == 1 and any(r.endswith(", bool, error)") for r in results)
                and not next(iter(optional)).startswith("(*")):
            return next(iter(optional)).replace(", error)", ", bool, error)")
        chains = []
        for r in results:
            if not (r.startswith("(*") and r.endswith(", error)")):
                return None
            c = r[2:].split(",", 1)[0]
            chains.append([c] + self.m.ancestors(c))
        for c in chains[0]:
            if all(c in chain for chain in chains[1:]):
                return f"(*{c}, error)"
        return None

    def aggregate_class(self, agg: dict, value: dict) -> str | None:
        """The class of an aggregate, as #aggregateClass of MEOS.js's
        codegen/ObjectGenerator.ts reads it: the leaf of the lattice whose prefix
        is the SQL type of its values (`tint` names TInt), as the object model
        reads a function's class off its prefix, else the class of the C type its
        transition takes them as."""
        sql = (agg.get("args") or [None])[0]
        for name, node in self.m.om["lattice"].items():
            if node.get("kind") == "leaf" and sql in (node.get("prefixes") or []):
                return name
        item = c_type(value).replace("const ", "").replace("struct ", "").strip()
        return self.m.class_for_ctype(item[:-1].strip()) if item.endswith("*") else None

    def aggregate_methods(self, cls: str) -> list[str]:
        """The aggregates over the values of a class, one function of the class
        each, built beside #method_for, whose #map_param and #map_return it calls
        for the transition's arguments and the final function's result, as
        #aggregateMethods of MEOS.js's codegen/ObjectGenerator.ts builds them:
        the catalog's `aggregates` #aggregate_class gives the class, so each
        transition of tMinAgg is a function of its own class (TIntTMinAgg,
        TFloatTMinAgg), named as an engine holding one function per name calls
        them, the aggregate's `altSqlName` or else its `sqlName`, after the class
        as #method_for names every function of a class. The function threads the
        transition over the values from a NULL state, as MEOS's C callers do, and
        answers the final function's result; the final function frees the state.
        An aggregate two transitions serve under one name over this class has no
        function of its own: its overloads take the same values and nothing
        tells them apart."""
        by_name: dict[str, list[tuple[str, str]]] = {}
        for agg in self.m.idl.get("aggregates") or []:
            transition = (agg.get("transition") or {}).get("meos")
            final = (agg.get("final") or {}).get("meos")
            f = transition and self.m.functions.get(transition)
            if not f or not final or len(f.get("params", [])) < 2:
                continue
            if self.aggregate_class(agg, f["params"][1]) != cls:
                continue
            name = agg.get("altSqlName") or agg["sqlName"]
            seen = by_name.setdefault(name, [])
            if (transition, final) not in seen:
                seen.append((transition, final))
        out = []
        for name, overloads in by_name.items():
            if len({t for t, _f in overloads}) > 1:
                self.deferred[cls].append(
                    f"{name}: aggregate served by several transitions "
                    + ", ".join(t for t, _f in overloads))
                continue
            transition, final = overloads[0]
            tsig, fsig = codegen.SIGNATURES.get(transition), codegen.SIGNATURES.get(final)
            # The state crosses as the one type the flat layer gives it in all
            # three slots, a handle it declares (*SkipList, *Set) or a bare
            # unsafe.Pointer, whose zero value is MEOS's NULL state.
            state = tsig.params[0][1] if tsig and tsig.params else None
            if (not tsig or not fsig or len(tsig.params) < 2
                    or not (state == "unsafe.Pointer" or state.startswith("*"))
                    or tsig.returns != [state] or len(fsig.params) != 1
                    or fsig.params[0][1] != state or len(fsig.returns) != 1):
                self.deferred[cls].append(
                    f"{name}: aggregate state not threadable, {transition} / {final}")
                continue
            f, ff = self.m.functions[transition], self.m.functions.get(final) or {}
            c_of = {codegen._go_param_name(p["name"]): c_type(p) for p in f.get("params", [])}
            item = self.map_param(tsig.params[1][1], "_v", c_of.get(tsig.params[1][0]))
            decl, args, ok = [], ["_state", item[1] if item else ""], item is not None
            enum_reads: list[tuple[str, str, str]] = []
            for pname, ptype in tsig.params[2:]:
                # An enumeration taken as its text (#enum_text_of), as a method takes it.
                reader = self.enum_text_of(c_of.get(pname))
                if reader:
                    decl.append(f"{ident(pname)} string")
                    args.append(f"_e_{pname}")
                    enum_reads.append((f"_e_{pname}", reader, ident(pname)))
                    continue
                mapped = self.map_param(ptype, ident(pname), c_of.get(pname))
                if mapped is None:
                    ok = False
                    break
                decl.append(f"{ident(pname)} {mapped[0]}")
                args.append(mapped[1])
            ret_c = c_type(ff.get("returnType"))
            ret = self.map_return(fsig.returns[0], "_r0", ret_c) if ok else None
            if not ok or ret is None:
                self.deferred[cls].append(
                    f"{name}: aggregate argument or result needs marshalling, "
                    f"{transition} / {final}")
                continue
            fname = cls + pascal(name)
            if fname in self.package_names:
                self.deferred[cls].append(f"{name}: {fname} is taken in the package")
                continue
            self.package_names.add(fname)
            gotype, expr = ret
            # MEOS's NULL state: a bare pointer's nil, or a handle the flat layer
            # declares holding a nil pointer, since its wrapper reads the handle's
            # own pointer (`state._inner`) and a nil handle has none to read.
            begin = (f"\tvar _state {self.qualify(state)}" if state == "unsafe.Pointer"
                     else f"\t_state := &{self.qualify(state)[1:]}{{}}")
            body = [
                begin,
                *[f"\t{local}, _err := functions.{reader}({arg})\n"
                  f"\tif _err != nil {{\n\t\treturn {zero(gotype)}, _err\n\t}}"
                  for local, reader, arg in enum_reads],
                "\tfor _, _v := range values {",
                # A nil value is a NULL row, which an aggregate of MobilityDB skips
                *(["\t\tif _v == nil {\n\t\t\tcontinue\n\t\t}"] if item[0].startswith("*") else []),
                f"\t\t_s, _err := functions.{tsig.go_name}({', '.join(args)})",
                f"\t\tif _err != nil {{\n\t\t\treturn {zero(gotype)}, _err\n\t\t}}",
                "\t\t_state = _s",
                "\t}",
                f"\t_r0, _err := functions.{fsig.go_name}(_state)",
                f"\tif _err != nil {{\n\t\treturn {zero(gotype)}, _err\n\t}}",
                f"\treturn {expr}, nil",
            ]
            # A value of an ancestor's C type is taken as this class's own.
            value = item[0]
            if value.lstrip("*") in self.m.ancestors(cls):
                value = f"*{cls}"
            head = (f"func {fname}({', '.join([f'values []{value}'] + decl)}) "
                    f"({gotype}, error) {{")
            self.emitted += 1
            out.append(f"// {fname} is the aggregate {name}: MEOS {transition} over "
                       f"the values, then {final}.\n{head}\n" + "\n".join(body) + "\n}\n")
        return out

    def emit_class(self, cls: str) -> str:
        spec = self.m.om["classes"].get(cls) or {"methods": []}
        parent = self.m.parent.get(cls)

        methods, seen, own, entries = [], set(), [], []
        release_fn = self.release_function(cls)
        for entry in [*spec["methods"], *self.handed.get(cls, [])]:
            if entry.get("ooExclude") or self.plumbing(entry):
                continue
            if self.takes_an_array(self.m.functions.get(entry["function"]) or {}):
                self.deferred[cls].append(
                    f"{entry['ooName']}: {entry['function']} frees or replaces the values of an array argument")
                continue
            if entry["function"] == release_fn:
                # The release the catalog states (#release_of): called by the user, it
                # releases the value through the handle, which then does not free
                # it a second time.
                name = pascal(entry["ooName"])
                methods.append(f"// {name} is MEOS {entry['function']}: it releases the value now,\n"
                               f"// as Free does.\nfunc (x *{cls}) {name}() error {{\n"
                               f"\tx.handle.Free()\n\treturn nil\n}}\n")
                continue
            code = self.method_for(cls, entry)
            if code is None:
                continue
            head = code.split("\n")[1]
            if head in seen:
                continue
            seen.add(head)
            methods.append(code)
            own.append(self.last)
            entries.append(entry)
        # A concrete class embeds its leaf, so a value of it is no value of its
        # template subtype: the class carries each instance member of its subtype,
        # one taking the subtype's struct as its receiver, as #emit_class of
        # MEOS.NET's tools/objectgen.py gives them; Go's outer method wins over an
        # embedded one of the same name. The subtype's other members stay on its class.
        subtype = self.m.subtype_of.get(cls)
        for entry in (self.m.om["classes"].get(subtype) or {}).get("methods", []) if subtype else []:
            f = self.m.functions.get(entry["function"]) or {}
            first = c_type((f.get("params") or [{}])[0]).replace("const ", "")
            if (entry.get("ooExclude") or self.plumbing(entry)
                    or self.takes_an_array(f) or first.strip() != f"{subtype} *"):
                continue
            code = self.method_for(cls, entry)
            if code is None or code.split("\n")[1] in seen:
                continue
            seen.add(code.split("\n")[1])
            methods.append(code)
            own.append(self.last)
            entries.append(entry)

        functions = dict(self.class_functions.get(parent, {}))
        functions.update({e.function: e for e in own if e.instance})
        self.class_functions[cls] = functions
        self.static_functions.update({e.function: e for e in own if not e.instance})
        self.package_names |= {e.name for e in own if not e.instance}
        self.take_portable_names(cls, methods, own, entries, functions)
        methods += self.portable_methods(cls, own, functions)
        methods += self.string_method(cls, functions)
        methods += self.operator_methods(cls, methods)
        methods += self.aggregate_methods(cls)

        methods = [self.keep_alive(m) for m in methods]
        byvalue = cls in self.byvalue
        # A handle class names its release in FromPointer (#release_of), which is
        # the flat layer's, so every class file imports it.
        uses_functions = True
        imports = [] if byvalue and not any("unsafe." in m for m in methods) else ['\t"unsafe"']
        if any("fmt.Errorf(" in m for m in methods):
            imports.insert(0, '\t"fmt"')
        if any("runtime.KeepAlive(" in m for m in methods):
            imports.insert(len(imports) - 1 if imports and imports[-1] == '\t"unsafe"' else len(imports),
                           '\t"runtime"')
        if uses_functions:
            imports.append(f'\t"{FUNCTIONS_IMPORT}"')

        out = [f"package {PACKAGE}\n",
               "import (\n" + "\n\n".join(imports) + "\n)\n"]

        doc = (self.m.om["lattice"].get(cls) or {}).get("doc") or ""
        if doc:
            out.append(f"// {cls} is {doc[0].lower() + doc[1:]}\n")

        if byvalue:
            # A value MEOS passes by value is held as that value: a type over the
            # flat layer's, converted at each call, with no handle to wrap.
            ctype = self.m.ctype[cls]
            out.append(f"// {cls} is a value MEOS passes by value, of C type {ctype}.\n"
                       f"type {cls} functions.{ctype}\n")
        else:
            out.append(f"type {cls} struct {{\n\t{parent if parent else 'handle'}\n}}\n")
            out.append(
                f"// {cls}FromPointer wraps a MEOS pointer, answering nil for nil so an\n"
                f"// absent MEOS result stays absent rather than becoming a live handle.\n"
                f"// The value answered owns p and releases it (#own): p is a value MEOS\n"
                f"// allocated and nothing else frees.\n"
                f"func {cls}FromPointer(p unsafe.Pointer) *{cls} {{\n"
                f"\tif p == nil {{\n\t\treturn nil\n\t}}\n"
                f"\tv := &{cls}{{}}\n\tv.own(p, {self.release_of(cls)})\n\treturn v\n}}\n")
            # A nil class has no field to reach the handle through, so the accessor of
            # the class tests it, as Inner() of the flat layer does: nil passes NULL.
            embedded = parent if parent else "handle"
            out.append(
                f"// Pointer answers the MEOS value x stands for, or nil for a nil x.\n"
                f"func (x *{cls}) Pointer() unsafe.Pointer {{\n"
                f"\tif x == nil {{\n\t\treturn nil\n\t}}\n"
                f"\treturn x.{embedded}.Pointer()\n}}\n")
        out.extend(methods)
        return "\n".join(out)

    def base_file(self) -> str:
        return (
            f"package {PACKAGE}\n\n"
            'import (\n\t"runtime"\n\t"sync/atomic"\n\t"unsafe"\n)\n\n'
            "// handle is the MEOS value every class in this package stands for.\n"
            "//\n"
            "// cgo types are package-scoped, so the *C.Temporal the functions package\n"
            "// holds and one declared here would be DIFFERENT Go types. The untyped\n"
            "// pointer is the only currency the two packages share, which is why each\n"
            "// class carries one and hands it across at every call.\n"
            "//\n"
            "// The value is OWNED by an owner the handle refers to: MEOS allocates every\n"
            "// value it answers and the Go collector cannot see that memory, so the\n"
            "// owner releases it, when Free is called or, failing that, when no value\n"
            "// of any class refers to the owner any more. Values of several classes may\n"
            "// share one owner (#Cast), and the value is released once.\n"
            "type handle struct {\n\to *owner\n}\n\n"
            "// owner holds a MEOS value and the release the catalog states for its class\n"
            "// (#own): nil releases nothing, for a value the catalog states no release\n"
            "// of. kept holds the owners of the values it reads until it is released\n"
            "// (#keepAlive), so the collector cannot release them first.\n"
            "type owner struct {\n\tptr     unsafe.Pointer\n\trelease func(unsafe.Pointer)\n"
            "\tkept    []*owner\n}\n\n"
            "// Pointer answers the MEOS value this handle stands for, or nil.\n"
            "func (h *handle) Pointer() unsafe.Pointer {\n"
            "\tif h == nil || h.o == nil {\n\t\treturn nil\n\t}\n\treturn h.o.ptr\n}\n\n"
            "// own makes a new owner of p, released by release once nothing refers to\n"
            "// it: p is a value MEOS allocated and nothing else frees.\n"
            "func (h *handle) own(p unsafe.Pointer, release func(unsafe.Pointer)) {\n"
            "\th.o = &owner{ptr: p, release: release}\n"
            "\truntime.SetFinalizer(h.o, (*owner).free)\n}\n\n"
            "func (o *owner) free() {\n"
            "\tif o.ptr != nil && o.release != nil {\n\t\to.release(o.ptr)\n\t\tfreed.Add(1)\n\t}\n"
            "\to.ptr = nil\n\to.kept = nil\n}\n\n"
            "// giveUp hands values a MEOS call took to MEOS (`params[].ownership` freed\n"
            "// or replaced): their owners release nothing, and every value sharing one\n"
            "// (#Cast) answers a nil Pointer afterwards.\n"
            "func giveUp(taken ...value) {\n"
            "\tfor _, v := range taken {\n"
            "\t\tif v.Pointer() == nil {\n\t\t\tcontinue\n\t\t}\n"
            "\t\tif o := v.base().o; o != nil {\n"
            "\t\t\truntime.SetFinalizer(o, nil)\n\t\t\to.ptr = nil\n\t\t\to.kept = nil\n\t\t}\n\t}\n}\n\n"
            "// keepAlive makes the owner of answer hold the owners of the values it reads\n"
            "// until it is released (`params[].ownership` borrowed): a cursor holds the\n"
            "// tree it walks.\n"
            "func keepAlive(answer value, kept ...value) {\n"
            "\to := answer.base().o\n\tif o == nil {\n\t\treturn\n\t}\n"
            "\tfor _, k := range kept {\n"
            "\t\tif ko := k.base().o; ko != nil {\n\t\t\to.kept = append(o.kept, ko)\n\t\t}\n\t}\n}\n\n"
            "// Free releases the MEOS value now rather than when nothing refers to it;\n"
            "// every value sharing it (#Cast) is unusable afterwards. A second call does\n"
            "// nothing.\n"
            "func (h *handle) Free() {\n"
            "\tif h == nil || h.o == nil {\n\t\treturn\n\t}\n"
            "\truntime.SetFinalizer(h.o, nil)\n\th.o.free()\n}\n\n"
            "func (h *handle) base() *handle { return h }\n\n"
            "// value is a value of any class of this package.\n"
            "type value interface {\n\tPointer() unsafe.Pointer\n\tbase() *handle\n}\n\n"
            "// Cast answers v as a value of the class T, sharing v's MEOS value rather\n"
            "// than owning it a second time, as FromPointer would: a TFloat read as a\n"
            "// Temporal is the same value, released once. A nil v answers nil. Cast\n"
            "// does not check that the value is of the class T.\n"
            "func Cast[T any, P interface {\n\t*T\n\tvalue\n}](v value) P {\n"
            "\tif v == nil || v.Pointer() == nil {\n\t\treturn nil\n\t}\n"
            "\tp := P(new(T))\n\tp.base().o = v.base().o\n\treturn p\n}\n\n"
            "// freed counts the values released, which the package's tests read.\n"
            "var freed atomic.Uint64\n")


def main() -> int:
    repo = Path(__file__).resolve().parent.parent

    ap = argparse.ArgumentParser()
    ap.add_argument("catalog", type=Path, nargs="?",
                    default=repo / "tools" / "meos-idl.json",
                    help="the catalog to project (default: tools/meos-idl.json, "
                         "where the refresh stages it)")
    ap.add_argument("--report", action="store_true",
                    help="print what each class deferred and why")
    args = ap.parse_args()

    # Fill codegen.SIGNATURES by RUNNING the flat generator, so which functions have a
    # wrapper is decided in one place. Re-deriving that here would be a second copy of
    # its exclusions, and the two would drift.
    stats = codegen.generate(args.catalog, repo / "functions")
    print(f"Flat layer: {stats['emitted']} wrappers, "
          f"{len(codegen.SIGNATURES)} signatures recorded", file=sys.stderr)

    idl = json.loads(args.catalog.read_text())
    model = Model(idl)
    gen = Generator(model)
    # A type the catalog marks bindingScope (host: the time types a binding
    # casts to its language's own; none: a type no binding carries) has no
    # class, as #check_scope_classes of MEOS-API refuses one in the model, so a
    # class over one stops the generation rather than reaching the object layer.
    encodings = idl.get("typeEncodings", {})
    scoped = sorted(f"{cls} ({model.ctype[cls]}, bindingScope "
                    f"{encodings[model.ctype[cls]]['bindingScope']})"
                    for cls in model.classes()
                    if encodings.get(model.ctype.get(cls), {}).get("bindingScope"))
    if scoped:
        sys.exit("objectgen: classes over types out of the object layer: "
                 + "; ".join(scoped))

    # The files of the classes, so the file of a class the model no longer has leaves
    # with the run that drops it, as #generate of tools/codegen.py clears the files of
    # its headers; the package's tests and examples (*_test.go) are not generated, and
    # stay
    out_dir = repo / PACKAGE
    out_dir.mkdir(parents=True, exist_ok=True)
    for stale in out_dir.glob("*.go"):
        if not stale.name.endswith("_test.go"):
            stale.unlink()
    (out_dir / "meos.go").write_text(generated("tools/objectgen.py") + gen.base_file())
    # A parent before its children, so a class reaches the methods its ancestors
    # emit (#emit_class reads them for String and the portable forms).
    for cls in sorted(model.classes(), key=lambda c: (model.depth(c), c)):
        (out_dir / f"{cls.lower()}.go").write_text(generated("tools/objectgen.py") + gen.emit_class(cls))

    (out_dir / "rows.go").write_text(generated("tools/objectgen.py") + gen.rows_file())
    total_deferred = sum(len(v) for v in gen.deferred.values())
    print(f"Object layer: {len(model.classes())} classes, {gen.emitted} methods, "
          f"{total_deferred} deferred", file=sys.stderr)
    if args.report:
        for cls in sorted(gen.deferred, key=lambda c: -len(gen.deferred[c])):
            print(f"--- {cls} ({len(gen.deferred[cls])} deferred)", file=sys.stderr)
            for reason in gen.deferred[cls]:
                print(f"      {reason}", file=sys.stderr)
    return 0


if __name__ == "__main__":
    sys.exit(main())
