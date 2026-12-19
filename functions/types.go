/*****************************************************************************
 *
 * This MobilityDB code is provided under The PostgreSQL License.
 * Copyright (c) 2020-2026, Université libre de Bruxelles and MobilityDB
 * contributors
 *
 * Permission to use, copy, modify, and distribute this software and its
 * documentation for any purpose, without fee, and without a written
 * agreement is hereby granted, provided that the above copyright notice and
 * this paragraph and the following two paragraphs appear in all copies.
 *
 * IN NO EVENT SHALL UNIVERSITE LIBRE DE BRUXELLES BE LIABLE TO ANY PARTY FOR
 * DIRECT, INDIRECT, SPECIAL, INCIDENTAL, OR CONSEQUENTIAL DAMAGES, INCLUDING
 * LOST PROFITS, ARISING OUT OF THE USE OF THIS SOFTWARE AND ITS DOCUMENTATION,
 * EVEN IF UNIVERSITE LIBRE DE BRUXELLES HAS BEEN ADVISED OF THE POSSIBILITY
 * OF SUCH DAMAGE.
 *
 * UNIVERSITE LIBRE DE BRUXELLES SPECIFICALLY DISCLAIMS ANY WARRANTIES,
 * INCLUDING, BUT NOT LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY
 * AND FITNESS FOR A PARTICULAR PURPOSE. THE SOFTWARE PROVIDED HEREUNDER IS ON
 * AN "AS IS" BASIS, AND UNIVERSITE LIBRE DE BRUXELLES HAS NO OBLIGATIONS TO
 * PROVIDE MAINTENANCE, SUPPORT, UPDATES, ENHANCEMENTS, OR MODIFICATIONS.
 *
 *****************************************************************************/

package functions

/*
#include <stddef.h>
#include "meos.h"
#include "meos_catalog.h"
#include "meos_cbuffer.h"
#include "meos_cellindex.h"
#include "meos_geo.h"
#include "meos_h3.h"
#include "meos_internal.h"
#include "meos_internal_geo.h"
#include "meos_json.h"
#include "meos_npoint.h"
#include "meos_pointcloud.h"
#include "meos_pose.h"
#include "meos_quadbin.h"
#include "meos_raster.h"
#include "meos_rgeo.h"
#include "meos_s2cell.h"
#include "pg_basetypes.h"
#include "pg_bool.h"
#include "pg_date.h"
#include "pg_float.h"
#include "pg_int.h"
#include "pg_interval.h"
#include "pg_text.h"
#include "pg_time.h"
#include "pg_timestamp.h"
#include "pointcloud/pgsql_compat.h"
*/
import "C"
import (
	"unsafe"
)

var _ = unsafe.Pointer(nil)

// -------------------- opaque handle types --------------------
type Temporal struct{ _inner *C.Temporal }

func (x *Temporal) Inner() *C.Temporal {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *Temporal) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func TemporalFromPointer(p unsafe.Pointer) *Temporal {
	if p == nil {
		return nil
	}
	return &Temporal{_inner: (*C.Temporal)(p)}
}

type TInstant struct{ _inner *C.TInstant }

func (x *TInstant) Inner() *C.TInstant {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *TInstant) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func TInstantFromPointer(p unsafe.Pointer) *TInstant {
	if p == nil {
		return nil
	}
	return &TInstant{_inner: (*C.TInstant)(p)}
}

type TSequence struct{ _inner *C.TSequence }

func (x *TSequence) Inner() *C.TSequence {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *TSequence) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func TSequenceFromPointer(p unsafe.Pointer) *TSequence {
	if p == nil {
		return nil
	}
	return &TSequence{_inner: (*C.TSequence)(p)}
}

type TSequenceSet struct{ _inner *C.TSequenceSet }

func (x *TSequenceSet) Inner() *C.TSequenceSet {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *TSequenceSet) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func TSequenceSetFromPointer(p unsafe.Pointer) *TSequenceSet {
	if p == nil {
		return nil
	}
	return &TSequenceSet{_inner: (*C.TSequenceSet)(p)}
}

type STBox struct{ _inner *C.STBox }

func (x *STBox) Inner() *C.STBox {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *STBox) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func STBoxFromPointer(p unsafe.Pointer) *STBox {
	if p == nil {
		return nil
	}
	return &STBox{_inner: (*C.STBox)(p)}
}

type TBox struct{ _inner *C.TBox }

func (x *TBox) Inner() *C.TBox {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *TBox) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func TBoxFromPointer(p unsafe.Pointer) *TBox {
	if p == nil {
		return nil
	}
	return &TBox{_inner: (*C.TBox)(p)}
}

type Span struct{ _inner *C.Span }

func (x *Span) Inner() *C.Span {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *Span) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func SpanFromPointer(p unsafe.Pointer) *Span {
	if p == nil {
		return nil
	}
	return &Span{_inner: (*C.Span)(p)}
}

type SpanSet struct{ _inner *C.SpanSet }

func (x *SpanSet) Inner() *C.SpanSet {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *SpanSet) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func SpanSetFromPointer(p unsafe.Pointer) *SpanSet {
	if p == nil {
		return nil
	}
	return &SpanSet{_inner: (*C.SpanSet)(p)}
}

type Set struct{ _inner *C.Set }

func (x *Set) Inner() *C.Set {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *Set) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func SetFromPointer(p unsafe.Pointer) *Set {
	if p == nil {
		return nil
	}
	return &Set{_inner: (*C.Set)(p)}
}

type Geom struct{ _inner *C.GSERIALIZED }

func (x *Geom) Inner() *C.GSERIALIZED {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *Geom) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func GeomFromPointer(p unsafe.Pointer) *Geom {
	if p == nil {
		return nil
	}
	return &Geom{_inner: (*C.GSERIALIZED)(p)}
}

type Interval struct{ _inner *C.Interval }

func (x *Interval) Inner() *C.Interval {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *Interval) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func IntervalFromPointer(p unsafe.Pointer) *Interval {
	if p == nil {
		return nil
	}
	return &Interval{_inner: (*C.Interval)(p)}
}

type Npoint struct{ _inner *C.Npoint }

func (x *Npoint) Inner() *C.Npoint {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *Npoint) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func NpointFromPointer(p unsafe.Pointer) *Npoint {
	if p == nil {
		return nil
	}
	return &Npoint{_inner: (*C.Npoint)(p)}
}

type Nsegment struct{ _inner *C.Nsegment }

func (x *Nsegment) Inner() *C.Nsegment {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *Nsegment) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func NsegmentFromPointer(p unsafe.Pointer) *Nsegment {
	if p == nil {
		return nil
	}
	return &Nsegment{_inner: (*C.Nsegment)(p)}
}

type Cbuffer struct{ _inner *C.Cbuffer }

func (x *Cbuffer) Inner() *C.Cbuffer {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *Cbuffer) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func CbufferFromPointer(p unsafe.Pointer) *Cbuffer {
	if p == nil {
		return nil
	}
	return &Cbuffer{_inner: (*C.Cbuffer)(p)}
}

type Pose struct{ _inner *C.Pose }

func (x *Pose) Inner() *C.Pose {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *Pose) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func PoseFromPointer(p unsafe.Pointer) *Pose {
	if p == nil {
		return nil
	}
	return &Pose{_inner: (*C.Pose)(p)}
}

type Jsonb struct{ _inner *C.Jsonb }

func (x *Jsonb) Inner() *C.Jsonb {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *Jsonb) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func JsonbFromPointer(p unsafe.Pointer) *Jsonb {
	if p == nil {
		return nil
	}
	return &Jsonb{_inner: (*C.Jsonb)(p)}
}

type JsonPath struct{ _inner *C.JsonPath }

func (x *JsonPath) Inner() *C.JsonPath {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *JsonPath) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func JsonPathFromPointer(p unsafe.Pointer) *JsonPath {
	if p == nil {
		return nil
	}
	return &JsonPath{_inner: (*C.JsonPath)(p)}
}

type Pcpoint struct{ _inner *C.Pcpoint }

func (x *Pcpoint) Inner() *C.Pcpoint {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *Pcpoint) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func PcpointFromPointer(p unsafe.Pointer) *Pcpoint {
	if p == nil {
		return nil
	}
	return &Pcpoint{_inner: (*C.Pcpoint)(p)}
}

type Pcpatch struct{ _inner *C.Pcpatch }

func (x *Pcpatch) Inner() *C.Pcpatch {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *Pcpatch) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func PcpatchFromPointer(p unsafe.Pointer) *Pcpatch {
	if p == nil {
		return nil
	}
	return &Pcpatch{_inner: (*C.Pcpatch)(p)}
}

type TPCBox struct{ _inner *C.TPCBox }

func (x *TPCBox) Inner() *C.TPCBox {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *TPCBox) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func TPCBoxFromPointer(p unsafe.Pointer) *TPCBox {
	if p == nil {
		return nil
	}
	return &TPCBox{_inner: (*C.TPCBox)(p)}
}

type MeosArray struct{ _inner *C.MeosArray }

func (x *MeosArray) Inner() *C.MeosArray {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *MeosArray) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func MeosArrayFromPointer(p unsafe.Pointer) *MeosArray {
	if p == nil {
		return nil
	}
	return &MeosArray{_inner: (*C.MeosArray)(p)}
}

type PCSchema struct{ _inner *C.PCSCHEMA }

func (x *PCSchema) Inner() *C.PCSCHEMA {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *PCSchema) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func PCSchemaFromPointer(p unsafe.Pointer) *PCSchema {
	if p == nil {
		return nil
	}
	return &PCSchema{_inner: (*C.PCSCHEMA)(p)}
}

type SkipList struct{ _inner *C.SkipList }

func (x *SkipList) Inner() *C.SkipList {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *SkipList) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func SkipListFromPointer(p unsafe.Pointer) *SkipList {
	if p == nil {
		return nil
	}
	return &SkipList{_inner: (*C.SkipList)(p)}
}

type RTree struct{ _inner *C.RTree }

func (x *RTree) Inner() *C.RTree {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *RTree) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func RTreeFromPointer(p unsafe.Pointer) *RTree {
	if p == nil {
		return nil
	}
	return &RTree{_inner: (*C.RTree)(p)}
}

type Match struct{ _inner *C.Match }

func (x *Match) Inner() *C.Match {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *Match) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func MatchFromPointer(p unsafe.Pointer) *Match {
	if p == nil {
		return nil
	}
	return &Match{_inner: (*C.Match)(p)}
}

type Box3D struct{ _inner *C.BOX3D }

func (x *Box3D) Inner() *C.BOX3D {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *Box3D) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func Box3DFromPointer(p unsafe.Pointer) *Box3D {
	if p == nil {
		return nil
	}
	return &Box3D{_inner: (*C.BOX3D)(p)}
}

type GBox struct{ _inner *C.GBOX }

func (x *GBox) Inner() *C.GBOX {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *GBox) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func GBoxFromPointer(p unsafe.Pointer) *GBox {
	if p == nil {
		return nil
	}
	return &GBox{_inner: (*C.GBOX)(p)}
}

type PJContext struct{ _inner *C.struct_pj_ctx }

func (x *PJContext) Inner() *C.struct_pj_ctx {
	if x == nil {
		return nil
	}
	return x._inner
}
func (x *PJContext) Pointer() unsafe.Pointer {
	if x == nil {
		return nil
	}
	return unsafe.Pointer(x._inner)
}
func PJContextFromPointer(p unsafe.Pointer) *PJContext {
	if p == nil {
		return nil
	}
	return &PJContext{_inner: (*C.struct_pj_ctx)(p)}
}

// -------------------- enums --------------------
type TempSubtype C.tempSubtype

const (
	ANYTEMPSUBTYPE TempSubtype = 0
	TINSTANT       TempSubtype = 1
	TSEQUENCE      TempSubtype = 2
	TSEQUENCESET   TempSubtype = 3
)

type InterpType C.interpType

const (
	INTERP_NONE InterpType = 0
	DISCRETE    InterpType = 1
	STEP        InterpType = 2
	LINEAR      InterpType = 3
)

type IndexSearchOp C.IndexSearchOp

const (
	INDEX_OVERLAPS     IndexSearchOp = 0
	INDEX_CONTAINS     IndexSearchOp = 1
	INDEX_CONTAINED_BY IndexSearchOp = 2
	INDEX_LEFT         IndexSearchOp = 3
	INDEX_OVERLEFT     IndexSearchOp = 4
	INDEX_RIGHT        IndexSearchOp = 5
	INDEX_OVERRIGHT    IndexSearchOp = 6
	INDEX_BELOW        IndexSearchOp = 7
	INDEX_OVERBELOW    IndexSearchOp = 8
	INDEX_ABOVE        IndexSearchOp = 9
	INDEX_OVERABOVE    IndexSearchOp = 10
	INDEX_FRONT        IndexSearchOp = 11
	INDEX_OVERFRONT    IndexSearchOp = 12
	INDEX_BACK         IndexSearchOp = 13
	INDEX_OVERBACK     IndexSearchOp = 14
	INDEX_BEFORE       IndexSearchOp = 15
	INDEX_OVERBEFORE   IndexSearchOp = 16
	INDEX_AFTER        IndexSearchOp = 17
	INDEX_OVERAFTER    IndexSearchOp = 18
	INDEX_SAME         IndexSearchOp = 19
	INDEX_ADJACENT     IndexSearchOp = 20
)

type SPTreeKind C.SPTreeKind

const (
	SPTREE_QUADTREE SPTreeKind = 0
	SPTREE_KDTREE   SPTreeKind = 1
)

type MeosType C.MeosType

const (
	T_UNKNOWN        MeosType = 0
	T_BOOL           MeosType = 1
	T_DATE           MeosType = 2
	T_DATEMULTIRANGE MeosType = 3
	T_DATERANGE      MeosType = 4
	T_DATESET        MeosType = 5
	T_DATESPAN       MeosType = 6
	T_DATESPANSET    MeosType = 7
	T_DOUBLE2        MeosType = 8
	T_DOUBLE3        MeosType = 9
	T_DOUBLE4        MeosType = 10
	T_FLOAT8         MeosType = 11
	T_FLOATSET       MeosType = 12
	T_FLOATSPAN      MeosType = 13
	T_FLOATSPANSET   MeosType = 14
	T_INT4           MeosType = 15
	T_INT4MULTIRANGE MeosType = 16
	T_INT4RANGE      MeosType = 17
	T_INTSET         MeosType = 18
	T_INTSPAN        MeosType = 19
	T_INTSPANSET     MeosType = 20
	T_INT8           MeosType = 21
	T_INT8MULTIRANGE MeosType = 52
	T_INT8RANGE      MeosType = 53
	T_BIGINTSET      MeosType = 22
	T_BIGINTSPAN     MeosType = 23
	T_BIGINTSPANSET  MeosType = 24
	T_STBOX          MeosType = 25
	T_TBOOL          MeosType = 26
	T_TBOX           MeosType = 27
	T_TDOUBLE2       MeosType = 28
	T_TDOUBLE3       MeosType = 29
	T_TDOUBLE4       MeosType = 30
	T_TEXT           MeosType = 31
	T_TEXTSET        MeosType = 32
	T_TFLOAT         MeosType = 33
	T_TIMESTAMPTZ    MeosType = 34
	T_TINT           MeosType = 35
	T_TSTZMULTIRANGE MeosType = 36
	T_TSTZRANGE      MeosType = 37
	T_TSTZSET        MeosType = 38
	T_TSTZSPAN       MeosType = 39
	T_TSTZSPANSET    MeosType = 40
	T_TTEXT          MeosType = 41
	T_GEOMETRY       MeosType = 42
	T_GEOMSET        MeosType = 43
	T_GEOGRAPHY      MeosType = 44
	T_GEOGSET        MeosType = 45
	T_TGEOMPOINT     MeosType = 46
	T_TGEOGPOINT     MeosType = 47
	T_NPOINT         MeosType = 48
	T_NPOINTSET      MeosType = 49
	T_NSEGMENT       MeosType = 50
	T_TNPOINT        MeosType = 51
	T_POSE           MeosType = 54
	T_POSESET        MeosType = 55
	T_TPOSE          MeosType = 56
	T_CBUFFER        MeosType = 57
	T_CBUFFERSET     MeosType = 58
	T_TCBUFFER       MeosType = 59
	T_TGEOMETRY      MeosType = 60
	T_TGEOGRAPHY     MeosType = 61
	T_TRGEOMETRY     MeosType = 62
	T_JSONB          MeosType = 63
	T_JSONPATH       MeosType = 64
	T_JSONBSET       MeosType = 65
	T_TJSONB         MeosType = 66
	T_TBIGINT        MeosType = 67
	T_H3INDEX        MeosType = 68
	T_H3INDEXSET     MeosType = 69
	T_TH3INDEX       MeosType = 70
	T_QUADBIN        MeosType = 71
	T_QUADBINSET     MeosType = 72
	T_TQUADBIN       MeosType = 73
	T_PCPOINT        MeosType = 74
	T_PCPOINTSET     MeosType = 75
	T_TPCPOINT       MeosType = 76
	T_PCPATCH        MeosType = 77
	T_PCPATCHSET     MeosType = 78
	T_TPCPATCH       MeosType = 79
	T_TPCBOX         MeosType = 80
	T_RAQUET         MeosType = 81
	T_POSECHAIN      MeosType = 82
	T_POSECHAINSET   MeosType = 83
	T_TPOSECHAIN     MeosType = 84
	T_S2CELL         MeosType = 85
	T_S2CELLSET      MeosType = 86
	T_TS2CELL        MeosType = 87
	T_RASTER         MeosType = 88
	NUM_MEOS_TYPES   MeosType = 89
)

type MeosOper C.MeosOper

const (
	UNKNOWN_OP        MeosOper = 0
	EQ_OP             MeosOper = 1
	NE_OP             MeosOper = 2
	LT_OP             MeosOper = 3
	LE_OP             MeosOper = 4
	GT_OP             MeosOper = 5
	GE_OP             MeosOper = 6
	ADJACENT_OP       MeosOper = 7
	UNION_OP          MeosOper = 8
	MINUS_OP          MeosOper = 9
	INTERSECT_OP      MeosOper = 10
	OVERLAPS_OP       MeosOper = 11
	CONTAINS_OP       MeosOper = 12
	CONTAINED_OP      MeosOper = 13
	SAME_OP           MeosOper = 14
	LEFT_OP           MeosOper = 15
	OVERLEFT_OP       MeosOper = 16
	RIGHT_OP          MeosOper = 17
	OVERRIGHT_OP      MeosOper = 18
	BELOW_OP          MeosOper = 19
	OVERBELOW_OP      MeosOper = 20
	ABOVE_OP          MeosOper = 21
	OVERABOVE_OP      MeosOper = 22
	FRONT_OP          MeosOper = 23
	OVERFRONT_OP      MeosOper = 24
	BACK_OP           MeosOper = 25
	OVERBACK_OP       MeosOper = 26
	BEFORE_OP         MeosOper = 27
	OVERBEFORE_OP     MeosOper = 28
	AFTER_OP          MeosOper = 29
	OVERAFTER_OP      MeosOper = 30
	EVEREQ_OP         MeosOper = 31
	EVERNE_OP         MeosOper = 32
	EVERLT_OP         MeosOper = 33
	EVERLE_OP         MeosOper = 34
	EVERGT_OP         MeosOper = 35
	EVERGE_OP         MeosOper = 36
	ALWAYSEQ_OP       MeosOper = 37
	ALWAYSNE_OP       MeosOper = 38
	ALWAYSLT_OP       MeosOper = 39
	ALWAYSLE_OP       MeosOper = 40
	ALWAYSGT_OP       MeosOper = 41
	ALWAYSGE_OP       MeosOper = 42
	TEMPCONTAINS_OP   MeosOper = 43
	TEMPCONTAINED_OP  MeosOper = 44
	EVEROVERLAPS_OP   MeosOper = 45
	ALWAYSOVERLAPS_OP MeosOper = 46
)

type SkipListType C.SkipListType

const (
	SKIPLIST_TEMPORAL SkipListType = 0
	SKIPLIST_KEYVALUE SkipListType = 1
)

type NullHandleType C.nullHandleType

const (
	NULL_INVALID   NullHandleType = 0
	NULL_ERROR     NullHandleType = 1
	NULL_JSON_NULL NullHandleType = 2
	NULL_DELETE    NullHandleType = 3
	NULL_RETURN    NullHandleType = 4
)

type MeosPixType C.MeosPixType

const (
	MEOS_PT_UINT8   MeosPixType = 0
	MEOS_PT_INT16   MeosPixType = 1
	MEOS_PT_INT32   MeosPixType = 2
	MEOS_PT_FLOAT32 MeosPixType = 3
	MEOS_PT_FLOAT64 MeosPixType = 4
	MEOS_PT_INT8    MeosPixType = 5
	MEOS_PT_UINT16  MeosPixType = 6
	MEOS_PT_UINT32  MeosPixType = 7
	MEOS_PT_INT64   MeosPixType = 8
	MEOS_PT_UINT64  MeosPixType = 9
	MEOS_PT_FLOAT16 MeosPixType = 10
)

// -------------------- named widths --------------------
type H3Index = uint64
type Quadbin = uint64
type S2CellId = uint64
