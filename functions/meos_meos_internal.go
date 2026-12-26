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

// cgo reads C.union_* as a union TYPE; alias the union operators so C.g<name> resolves them as functions.
#define gunion_bigint_set union_bigint_set
#define gunion_bigint_span union_bigint_span
#define gunion_bigint_spanset union_bigint_spanset
#define gunion_cbuffer_set union_cbuffer_set
#define gunion_date_set union_date_set
#define gunion_date_span union_date_span
#define gunion_date_spanset union_date_spanset
#define gunion_float_set union_float_set
#define gunion_float_span union_float_span
#define gunion_float_spanset union_float_spanset
#define gunion_geo_set union_geo_set
#define gunion_h3index_set union_h3index_set
#define gunion_int_set union_int_set
#define gunion_int_span union_int_span
#define gunion_int_spanset union_int_spanset
#define gunion_jsonb_set union_jsonb_set
#define gunion_npoint_set union_npoint_set
#define gunion_pcpatch_set union_pcpatch_set
#define gunion_pcpoint_set union_pcpoint_set
#define gunion_pose_set union_pose_set
#define gunion_posechain_set union_posechain_set
#define gunion_quadbin_set union_quadbin_set
#define gunion_s2cell_set union_s2cell_set
#define gunion_set_bigint union_set_bigint
#define gunion_set_cbuffer union_set_cbuffer
#define gunion_set_date union_set_date
#define gunion_set_float union_set_float
#define gunion_set_geo union_set_geo
#define gunion_set_h3index union_set_h3index
#define gunion_set_int union_set_int
#define gunion_set_jsonb union_set_jsonb
#define gunion_set_npoint union_set_npoint
#define gunion_set_pcpatch union_set_pcpatch
#define gunion_set_pcpoint union_set_pcpoint
#define gunion_set_pose union_set_pose
#define gunion_set_posechain union_set_posechain
#define gunion_set_quadbin union_set_quadbin
#define gunion_set_s2cell union_set_s2cell
#define gunion_set_set union_set_set
#define gunion_set_span union_set_span
#define gunion_set_spanset union_set_spanset
#define gunion_set_text union_set_text
#define gunion_set_timestamptz union_set_timestamptz
#define gunion_set_value union_set_value
#define gunion_span_bigint union_span_bigint
#define gunion_span_date union_span_date
#define gunion_span_float union_span_float
#define gunion_span_int union_span_int
#define gunion_span_set union_span_set
#define gunion_span_span union_span_span
#define gunion_span_spanset union_span_spanset
#define gunion_span_timestamptz union_span_timestamptz
#define gunion_span_value union_span_value
#define gunion_spanset_bigint union_spanset_bigint
#define gunion_spanset_date union_spanset_date
#define gunion_spanset_float union_spanset_float
#define gunion_spanset_int union_spanset_int
#define gunion_spanset_set union_spanset_set
#define gunion_spanset_span union_spanset_span
#define gunion_spanset_spanset union_spanset_spanset
#define gunion_spanset_timestamptz union_spanset_timestamptz
#define gunion_spanset_value union_spanset_value
#define gunion_stbox_stbox union_stbox_stbox
#define gunion_tbox_tbox union_tbox_tbox
#define gunion_text_set union_text_set
#define gunion_timestamptz_set union_timestamptz_set
#define gunion_timestamptz_span union_timestamptz_span
#define gunion_timestamptz_spanset union_timestamptz_spanset
#define gunion_tpcbox_tpcbox union_tpcbox_tpcbox
#define gunion_value_set union_value_set
#define gunion_value_span union_value_span
#define gunion_value_spanset union_value_spanset
*/
import "C"
import (
	"unsafe"
)

var _ = unsafe.Pointer(nil)

// MeosAlloc wraps MEOS C function meos_alloc.
func MeosAlloc(size uint) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.meos_alloc(C.size_t(size))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// MeosAlloc0 wraps MEOS C function meos_alloc0.
func MeosAlloc0(size uint) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.meos_alloc0(C.size_t(size))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// MeosAllocNoexit wraps MEOS C function meos_alloc_noexit.
func MeosAllocNoexit(size uint) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.meos_alloc_noexit(C.size_t(size))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// MeosRealloc wraps MEOS C function meos_realloc.
func MeosRealloc(ptr unsafe.Pointer, size uint) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.meos_realloc(unsafe.Pointer(ptr), C.size_t(size))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// MeosInitializeMemory wraps MEOS C function meos_initialize_memory.
func MeosInitializeMemory(create_fn unsafe.Pointer, aggregate_fn unsafe.Pointer, switch_fn unsafe.Pointer) (_err error) {
	C.meos_errno_reset()
	C.meos_initialize_memory((*[0]byte)(create_fn), (*[0]byte)(aggregate_fn), (*[0]byte)(switch_fn))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosMemoryCreate wraps MEOS C function meos_memory_create.
func MeosMemoryCreate(name string) (_r0 unsafe.Pointer, _err error) {
	_c_name := C.CString(name)
	defer C.free(unsafe.Pointer(_c_name))
	C.meos_errno_reset()
	_cret := C.meos_memory_create(_c_name)
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// MeosMemoryAggregate wraps MEOS C function meos_memory_aggregate.
func MeosMemoryAggregate() (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.meos_memory_aggregate()
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// MeosMemorySwitch wraps MEOS C function meos_memory_switch.
func MeosMemorySwitch(memory unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.meos_memory_switch((*C.struct_MeosMemory)(unsafe.Pointer(memory)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// MeosArrayAddIntl wraps MEOS C function meos_array_add_intl.
func MeosArrayAddIntl(array *MeosArray, value unsafe.Pointer) (_err error) {
	C.meos_errno_reset()
	C.meos_array_add_intl(array._inner, unsafe.Pointer(value))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosArrayGetIntl wraps MEOS C function meos_array_get_intl.
func MeosArrayGetIntl(array *MeosArray, n int) (_r0 unsafe.Pointer, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "MeosArrayGetIntl(n)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.meos_array_get_intl(array._inner, C.int(_n_n))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// MeosArrayCountIntl wraps MEOS C function meos_array_count_intl.
func MeosArrayCountIntl(array *MeosArray) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.meos_array_count_intl(array._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// PrngGetGenerationRng wraps MEOS C function prng_get_generation_rng.
func PrngGetGenerationRng() (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.prng_get_generation_rng()
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// PrngGetAggregationRng wraps MEOS C function prng_get_aggregation_rng.
func PrngGetAggregationRng() (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.prng_get_aggregation_rng()
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// MeosRandomDouble wraps MEOS C function meos_random_double.
func MeosRandomDouble(rng unsafe.Pointer) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.meos_random_double((*C.struct_pg_prng_state)(unsafe.Pointer(rng)))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// MeosRandomExponential wraps MEOS C function meos_random_exponential.
func MeosRandomExponential(rng unsafe.Pointer, mean float64) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.meos_random_exponential((*C.struct_pg_prng_state)(unsafe.Pointer(rng)), C.double(mean))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// MeosRandomBinomial20Half wraps MEOS C function meos_random_binomial20_half.
func MeosRandomBinomial20Half(rng unsafe.Pointer) (_r0 uint32, _err error) {
	C.meos_errno_reset()
	_cret := C.meos_random_binomial20_half((*C.struct_pg_prng_state)(unsafe.Pointer(rng)))
	if _err = meosError(); _err != nil {
		return
	}
	return uint32(_cret), nil
}

// BasetypeIn wraps MEOS C function basetype_in.
func BasetypeIn(str string, basetype MeosType, end bool) (_r0 bool, _r1 uintptr, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	var _out_result C.Datum
	C.meos_errno_reset()
	_cret := C.basetype_in(_c_str, C.MeosType(basetype), C.bool(end), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), uintptr(_out_result), nil
}

// DatumCeil wraps MEOS C function datum_ceil.
func DatumCeil(d uintptr) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.datum_ceil(C.Datum(d))
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// DatumDegrees wraps MEOS C function datum_degrees.
func DatumDegrees(d uintptr, normalize uintptr) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.datum_degrees(C.Datum(d), C.Datum(normalize))
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// DatumFloatRound wraps MEOS C function datum_float_round.
func DatumFloatRound(value uintptr, size uintptr) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.datum_float_round(C.Datum(value), C.Datum(size))
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// DatumFloor wraps MEOS C function datum_floor.
func DatumFloor(d uintptr) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.datum_floor(C.Datum(d))
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// DatumHash wraps MEOS C function datum_hash.
func DatumHash(d uintptr, basetype MeosType) (_r0 uint32, _err error) {
	C.meos_errno_reset()
	_cret := C.datum_hash(C.Datum(d), C.MeosType(basetype))
	if _err = meosError(); _err != nil {
		return
	}
	return uint32(_cret), nil
}

// DatumHashExtended wraps MEOS C function datum_hash_extended.
func DatumHashExtended(d uintptr, basetype MeosType, seed uint64) (_r0 uint64, _err error) {
	C.meos_errno_reset()
	_cret := C.datum_hash_extended(C.Datum(d), C.MeosType(basetype), C.uint64_t(seed))
	if _err = meosError(); _err != nil {
		return
	}
	return uint64(_cret), nil
}

// DatumRadians wraps MEOS C function datum_radians.
func DatumRadians(d uintptr) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.datum_radians(C.Datum(d))
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// FloatspanRoundSet wraps MEOS C function floatspan_round_set.
func FloatspanRoundSet(s *Span, maxdd int) (_r0 *Span, _err error) {
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "FloatspanRoundSet(maxdd)"); _err != nil {
		return
	}
	var _out_result C.Span
	C.meos_errno_reset()
	C.floatspan_round_set(s._inner, C.int(_n_maxdd), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: &_out_result}, nil
}

// SetIn wraps MEOS C function set_in.
func SetIn(str string, settype MeosType) (_r0 *Set, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.set_in(_c_str, C.MeosType(settype))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// SpanIn wraps MEOS C function span_in.
func SpanIn(str string, spantype MeosType) (_r0 *Span, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.span_in(_c_str, C.MeosType(spantype))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SpansetIn wraps MEOS C function spanset_in.
func SpansetIn(str string, spantype MeosType) (_r0 *SpanSet, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.spanset_in(_c_str, C.MeosType(spantype))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// SetMake wraps MEOS C function set_make.
func SetMake(values unsafe.Pointer, count int, basetype MeosType, order bool) (_r0 *Set, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "SetMake(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.set_make((*C.Datum)(unsafe.Pointer(values)), C.int(_n_count), C.MeosType(basetype), C.bool(order))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// SetMakeExp wraps MEOS C function set_make_exp.
func SetMakeExp(values unsafe.Pointer, count int, maxcount int, basetype MeosType, order bool) (_r0 *Set, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "SetMakeExp(count)"); _err != nil {
		return
	}
	var _n_maxcount int32
	if _n_maxcount, _err = Int32Of(maxcount, "SetMakeExp(maxcount)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.set_make_exp((*C.Datum)(unsafe.Pointer(values)), C.int(_n_count), C.int(_n_maxcount), C.MeosType(basetype), C.bool(order))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// SetMakeFree wraps MEOS C function set_make_free.
func SetMakeFree(values unsafe.Pointer, count int, basetype MeosType, order bool) (_r0 *Set, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "SetMakeFree(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.set_make_free((*C.Datum)(unsafe.Pointer(values)), C.int(_n_count), C.MeosType(basetype), C.bool(order))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// SpanMake wraps MEOS C function span_make.
func SpanMake(lower uintptr, upper uintptr, lower_inc bool, upper_inc bool, basetype MeosType) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.span_make(C.Datum(lower), C.Datum(upper), C.bool(lower_inc), C.bool(upper_inc), C.MeosType(basetype))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TODO span_set: SpanSet is taken in the package by a type
// func SpanSet(...) { /* not yet handled by codegen */ }

// SpansetMakeExp wraps MEOS C function spanset_make_exp.
func SpansetMakeExp(spans *Span, count int, maxcount int, normalize bool, order bool) (_r0 *SpanSet, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "SpansetMakeExp(count)"); _err != nil {
		return
	}
	var _n_maxcount int32
	if _n_maxcount, _err = Int32Of(maxcount, "SpansetMakeExp(maxcount)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.spanset_make_exp(spans._inner, C.int(_n_count), C.int(_n_maxcount), C.bool(normalize), C.bool(order))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// SpansetMakeFree wraps MEOS C function spanset_make_free.
func SpansetMakeFree(spans *Span, count int, normalize bool, order bool) (_r0 *SpanSet, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "SpansetMakeFree(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.spanset_make_free(spans._inner, C.int(_n_count), C.bool(normalize), C.bool(order))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// SetSortkeyIntl wraps MEOS C function set_sortkey_intl.
func SetSortkeyIntl(s *Set, size unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.set_sortkey_intl(s._inner, (*C.size_t)(unsafe.Pointer(size)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SpanSortkeyIntl wraps MEOS C function span_sortkey_intl.
func SpanSortkeyIntl(s *Span, size unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.span_sortkey_intl(s._inner, (*C.size_t)(unsafe.Pointer(size)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SpansetSortkeyIntl wraps MEOS C function spanset_sortkey_intl.
func SpansetSortkeyIntl(ss *SpanSet, size unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_sortkey_intl(ss._inner, (*C.size_t)(unsafe.Pointer(size)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SetSpan wraps MEOS C function set_span.
func SetSpan(s *Set) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.set_span(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SetSpanset wraps MEOS C function set_spanset.
func SetSpanset(s *Set) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.set_spanset(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// ValueSetSpan wraps MEOS C function value_set_span.
func ValueSetSpan(value uintptr, basetype MeosType) (_r0 *Span, _err error) {
	var _out_s C.Span
	C.meos_errno_reset()
	C.value_set_span(C.Datum(value), C.MeosType(basetype), &_out_s)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: &_out_s}, nil
}

// ValueSet wraps MEOS C function value_set.
func ValueSet(d uintptr, basetype MeosType) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.value_set(C.Datum(d), C.MeosType(basetype))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// ValueSpan wraps MEOS C function value_span.
func ValueSpan(d uintptr, basetype MeosType) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.value_span(C.Datum(d), C.MeosType(basetype))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// ValueSpanset wraps MEOS C function value_spanset.
func ValueSpanset(d uintptr, basetype MeosType) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.value_spanset(C.Datum(d), C.MeosType(basetype))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// NumspanWidth wraps MEOS C function numspan_width.
func NumspanWidth(s *Span) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.numspan_width(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// NumspansetWidth wraps MEOS C function numspanset_width.
func NumspansetWidth(ss *SpanSet, boundspan bool) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.numspanset_width(ss._inner, C.bool(boundspan))
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// SetEndValue wraps MEOS C function set_end_value.
func SetEndValue(s *Set) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.set_end_value(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// SetSetSubspan wraps MEOS C function set_set_subspan.
func SetSetSubspan(s *Set, minidx int, maxidx int) (_r0 *Span, _err error) {
	var _n_minidx int32
	if _n_minidx, _err = Int32Of(minidx, "SetSetSubspan(minidx)"); _err != nil {
		return
	}
	var _n_maxidx int32
	if _n_maxidx, _err = Int32Of(maxidx, "SetSetSubspan(maxidx)"); _err != nil {
		return
	}
	var _out_result C.Span
	C.meos_errno_reset()
	C.set_set_subspan(s._inner, C.int(_n_minidx), C.int(_n_maxidx), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: &_out_result}, nil
}

// SetSetSpan wraps MEOS C function set_set_span.
func SetSetSpan(s *Set) (_r0 *Span, _err error) {
	var _out_result C.Span
	C.meos_errno_reset()
	C.set_set_span(s._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: &_out_result}, nil
}

// SetStartValue wraps MEOS C function set_start_value.
func SetStartValue(s *Set) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.set_start_value(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// SetValueN wraps MEOS C function set_value_n.
func SetValueN(s *Set, n int) (_r0 bool, _r1 uintptr, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "SetValueN(n)"); _err != nil {
		return
	}
	var _out_result C.Datum
	C.meos_errno_reset()
	_cret := C.set_value_n(s._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), uintptr(_out_result), nil
}

// SetVals wraps MEOS C function set_vals.
func SetVals(s *Set) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.set_vals(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SetValues wraps MEOS C function set_values.
func SetValues(s *Set, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.set_values(s._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SpansetLower wraps MEOS C function spanset_lower.
func SpansetLower(ss *SpanSet) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_lower(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// SpansetSps wraps MEOS C function spanset_sps.
func SpansetSps(ss *SpanSet, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_sps(ss._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SpansetUpper wraps MEOS C function spanset_upper.
func SpansetUpper(ss *SpanSet) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_upper(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// DatespanSetTstzspan wraps MEOS C function datespan_set_tstzspan.
func DatespanSetTstzspan(s1 *Span, s2 *Span) (_err error) {
	C.meos_errno_reset()
	C.datespan_set_tstzspan(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// BigintspanSetFloatspan wraps MEOS C function bigintspan_set_floatspan.
func BigintspanSetFloatspan(s1 *Span, s2 *Span) (_err error) {
	C.meos_errno_reset()
	C.bigintspan_set_floatspan(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// BigintspanSetIntspan wraps MEOS C function bigintspan_set_intspan.
func BigintspanSetIntspan(s1 *Span, s2 *Span) (_err error) {
	C.meos_errno_reset()
	C.bigintspan_set_intspan(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// FloatspanSetBigintspan wraps MEOS C function floatspan_set_bigintspan.
func FloatspanSetBigintspan(s1 *Span, s2 *Span) (_err error) {
	C.meos_errno_reset()
	C.floatspan_set_bigintspan(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// FloatspanSetIntspan wraps MEOS C function floatspan_set_intspan.
func FloatspanSetIntspan(s1 *Span, s2 *Span) (_err error) {
	C.meos_errno_reset()
	C.floatspan_set_intspan(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// IntspanSetBigintspan wraps MEOS C function intspan_set_bigintspan.
func IntspanSetBigintspan(s1 *Span, s2 *Span) (_err error) {
	C.meos_errno_reset()
	C.intspan_set_bigintspan(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// IntspanSetFloatspan wraps MEOS C function intspan_set_floatspan.
func IntspanSetFloatspan(s1 *Span, s2 *Span) (_err error) {
	C.meos_errno_reset()
	C.intspan_set_floatspan(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// NumsetShiftScale wraps MEOS C function numset_shift_scale.
func NumsetShiftScale(s *Set, shift uintptr, width uintptr, hasshift bool, haswidth bool) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.numset_shift_scale(s._inner, C.Datum(shift), C.Datum(width), C.bool(hasshift), C.bool(haswidth))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TstzsetShiftScaleIntl wraps MEOS C function tstzset_shift_scale_intl.
func TstzsetShiftScaleIntl(s *Set, shift *Interval, duration *Interval) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzset_shift_scale_intl(s._inner, shift._inner, duration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// NumspanExpand wraps MEOS C function numspan_expand.
func NumspanExpand(s *Span, value uintptr) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.numspan_expand(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// NumspanShiftScale wraps MEOS C function numspan_shift_scale.
func NumspanShiftScale(s *Span, shift uintptr, width uintptr, hasshift bool, haswidth bool) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.numspan_shift_scale(s._inner, C.Datum(shift), C.Datum(width), C.bool(hasshift), C.bool(haswidth))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TstzspanShiftScaleIntl wraps MEOS C function tstzspan_shift_scale_intl.
func TstzspanShiftScaleIntl(s *Span, shift *Interval, duration *Interval) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspan_shift_scale_intl(s._inner, shift._inner, duration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// NumspansetShiftScale wraps MEOS C function numspanset_shift_scale.
func NumspansetShiftScale(ss *SpanSet, shift uintptr, width uintptr, hasshift bool, haswidth bool) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.numspanset_shift_scale(ss._inner, C.Datum(shift), C.Datum(width), C.bool(hasshift), C.bool(haswidth))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// TstzspansetShiftScaleIntl wraps MEOS C function tstzspanset_shift_scale_intl.
func TstzspansetShiftScaleIntl(ss *SpanSet, shift *Interval, duration *Interval) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspanset_shift_scale_intl(ss._inner, shift._inner, duration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// SetCompact wraps MEOS C function set_compact.
func SetCompact(s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.set_compact(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// SpanExpand wraps MEOS C function span_expand.
func SpanExpand(s1 *Span, s2 *Span) (_err error) {
	C.meos_errno_reset()
	C.span_expand(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// SuperUnionSpanSpan wraps MEOS C function super_union_span_span.
func SuperUnionSpanSpan(s1 *Span, s2 *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.super_union_span_span(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SpansetCompact wraps MEOS C function spanset_compact.
func SpansetCompact(ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_compact(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// TBOXExpandValue wraps MEOS C function tbox_expand_value.
func TBOXExpandValue(bbox *TBox, value uintptr, basetyp MeosType) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_expand_value(bbox._inner, C.Datum(value), C.MeosType(basetyp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TextcatTextsetTextCommon wraps MEOS C function textcat_textset_text_common.
func TextcatTextsetTextCommon(s *Set, txt string, invert bool) (_r0 *Set, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.textcat_textset_text_common(s._inner, _c_txt, C.bool(invert))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TstzspanSetDatespan wraps MEOS C function tstzspan_set_datespan.
func TstzspanSetDatespan(s1 *Span, s2 *Span) (_err error) {
	C.meos_errno_reset()
	C.tstzspan_set_datespan(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// AdjacentSpanValue wraps MEOS C function adjacent_span_value.
func AdjacentSpanValue(s *Span, value uintptr) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_span_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentSpansetValue wraps MEOS C function adjacent_spanset_value.
func AdjacentSpansetValue(ss *SpanSet, value uintptr) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_spanset_value(ss._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentValueSpanset wraps MEOS C function adjacent_value_spanset.
func AdjacentValueSpanset(value uintptr, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_value_spanset(C.Datum(value), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedValueSet wraps MEOS C function contained_value_set.
func ContainedValueSet(value uintptr, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_value_set(C.Datum(value), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedValueSpan wraps MEOS C function contained_value_span.
func ContainedValueSpan(value uintptr, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_value_span(C.Datum(value), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedValueSpanset wraps MEOS C function contained_value_spanset.
func ContainedValueSpanset(value uintptr, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_value_spanset(C.Datum(value), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSetValue wraps MEOS C function contains_set_value.
func ContainsSetValue(s *Set, value uintptr) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_set_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSpanValue wraps MEOS C function contains_span_value.
func ContainsSpanValue(s *Span, value uintptr) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_span_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSpansetValue wraps MEOS C function contains_spanset_value.
func ContainsSpansetValue(ss *SpanSet, value uintptr) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_spanset_value(ss._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftSetValue wraps MEOS C function left_set_value.
func LeftSetValue(s *Set, value uintptr) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_set_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftSpanValue wraps MEOS C function left_span_value.
func LeftSpanValue(s *Span, value uintptr) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_span_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftSpansetValue wraps MEOS C function left_spanset_value.
func LeftSpansetValue(ss *SpanSet, value uintptr) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_spanset_value(ss._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftValueSet wraps MEOS C function left_value_set.
func LeftValueSet(value uintptr, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_value_set(C.Datum(value), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftValueSpan wraps MEOS C function left_value_span.
func LeftValueSpan(value uintptr, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_value_span(C.Datum(value), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftValueSpanset wraps MEOS C function left_value_spanset.
func LeftValueSpanset(value uintptr, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_value_spanset(C.Datum(value), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftSetValue wraps MEOS C function overleft_set_value.
func OverleftSetValue(s *Set, value uintptr) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_set_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftSpanValue wraps MEOS C function overleft_span_value.
func OverleftSpanValue(s *Span, value uintptr) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_span_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftSpansetValue wraps MEOS C function overleft_spanset_value.
func OverleftSpansetValue(ss *SpanSet, value uintptr) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_spanset_value(ss._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftValueSet wraps MEOS C function overleft_value_set.
func OverleftValueSet(value uintptr, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_value_set(C.Datum(value), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftValueSpan wraps MEOS C function overleft_value_span.
func OverleftValueSpan(value uintptr, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_value_span(C.Datum(value), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftValueSpanset wraps MEOS C function overleft_value_spanset.
func OverleftValueSpanset(value uintptr, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_value_spanset(C.Datum(value), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightSetValue wraps MEOS C function overright_set_value.
func OverrightSetValue(s *Set, value uintptr) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_set_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightSpanValue wraps MEOS C function overright_span_value.
func OverrightSpanValue(s *Span, value uintptr) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_span_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightSpansetValue wraps MEOS C function overright_spanset_value.
func OverrightSpansetValue(ss *SpanSet, value uintptr) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_spanset_value(ss._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightValueSet wraps MEOS C function overright_value_set.
func OverrightValueSet(value uintptr, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_value_set(C.Datum(value), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightValueSpan wraps MEOS C function overright_value_span.
func OverrightValueSpan(value uintptr, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_value_span(C.Datum(value), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightValueSpanset wraps MEOS C function overright_value_spanset.
func OverrightValueSpanset(value uintptr, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_value_spanset(C.Datum(value), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightValueSet wraps MEOS C function right_value_set.
func RightValueSet(value uintptr, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_value_set(C.Datum(value), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightSetValue wraps MEOS C function right_set_value.
func RightSetValue(s *Set, value uintptr) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_set_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightValueSpan wraps MEOS C function right_value_span.
func RightValueSpan(value uintptr, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_value_span(C.Datum(value), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightValueSpanset wraps MEOS C function right_value_spanset.
func RightValueSpanset(value uintptr, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_value_spanset(C.Datum(value), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightSpanValue wraps MEOS C function right_span_value.
func RightSpanValue(s *Span, value uintptr) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_span_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightSpansetValue wraps MEOS C function right_spanset_value.
func RightSpansetValue(ss *SpanSet, value uintptr) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_spanset_value(ss._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BboxType wraps MEOS C function bbox_type.
func BboxType(bboxtype MeosType) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.bbox_type(C.MeosType(bboxtype))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BboxGetSize wraps MEOS C function bbox_get_size.
func BboxGetSize(bboxtype MeosType) (_r0 uint, _err error) {
	C.meos_errno_reset()
	_cret := C.bbox_get_size(C.MeosType(bboxtype))
	if _err = meosError(); _err != nil {
		return
	}
	return uint(_cret), nil
}

// BboxMaxDims wraps MEOS C function bbox_max_dims.
func BboxMaxDims(bboxtype MeosType) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.bbox_max_dims(C.MeosType(bboxtype))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// TemporalBboxEq wraps MEOS C function temporal_bbox_eq.
func TemporalBboxEq(box1 unsafe.Pointer, box2 unsafe.Pointer, temptype MeosType) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_bbox_eq(unsafe.Pointer(box1), unsafe.Pointer(box2), C.MeosType(temptype))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TemporalBboxCmp wraps MEOS C function temporal_bbox_cmp.
func TemporalBboxCmp(box1 unsafe.Pointer, box2 unsafe.Pointer, temptype MeosType) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_bbox_cmp(unsafe.Pointer(box1), unsafe.Pointer(box2), C.MeosType(temptype))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EnsureBboxTemporalCompatible wraps MEOS C function ensure_bbox_temporal_compatible.
func EnsureBboxTemporalCompatible(bboxtype MeosType, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.ensure_bbox_temporal_compatible(C.MeosType(bboxtype), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// EnsureSameIndexBboxtype wraps MEOS C function ensure_same_index_bboxtype.
func EnsureSameIndexBboxtype(bboxtype1 MeosType, bboxtype2 MeosType) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.ensure_same_index_bboxtype(C.MeosType(bboxtype1), C.MeosType(bboxtype2))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// EnsureIndexSpansType wraps MEOS C function ensure_index_spans_type.
func EnsureIndexSpansType(bboxtype MeosType, spans *Span, count int) (_r0 bool, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "EnsureIndexSpansType(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.ensure_index_spans_type(C.MeosType(bboxtype), spans._inner, C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// EnsureIndexJoinOp wraps MEOS C function ensure_index_join_op.
func EnsureIndexJoinOp(op IndexSearchOp) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.ensure_index_join_op(C.IndexSearchOp(op))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BboxSameStructure wraps MEOS C function bbox_same_structure.
func BboxSameStructure(bboxtype MeosType, box1 unsafe.Pointer, box2 unsafe.Pointer) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.bbox_same_structure(C.MeosType(bboxtype), unsafe.Pointer(box1), unsafe.Pointer(box2))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// EnsureIndexOp wraps MEOS C function ensure_index_op.
func EnsureIndexOp(bboxtype MeosType, op IndexSearchOp) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.ensure_index_op(C.MeosType(bboxtype), C.IndexSearchOp(op))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// IndexOpIsValid wraps MEOS C function index_op_is_valid.
func IndexOpIsValid(bboxtype MeosType, op IndexSearchOp, bbox unsafe.Pointer, query unsafe.Pointer) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.index_op_is_valid(C.MeosType(bboxtype), C.IndexSearchOp(op), unsafe.Pointer(bbox), unsafe.Pointer(query))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// IndexOpApply wraps MEOS C function index_op_apply.
func IndexOpApply(bboxtype MeosType, op IndexSearchOp, bbox unsafe.Pointer, query unsafe.Pointer) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.index_op_apply(C.MeosType(bboxtype), C.IndexSearchOp(op), unsafe.Pointer(bbox), unsafe.Pointer(query))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// IndexQueryProject wraps MEOS C function index_query_project.
func IndexQueryProject(bboxtype MeosType, query unsafe.Pointer, bbox unsafe.Pointer, result unsafe.Pointer) (_err error) {
	C.meos_errno_reset()
	C.index_query_project(C.MeosType(bboxtype), unsafe.Pointer(query), unsafe.Pointer(bbox), unsafe.Pointer(result))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// IndexDistanceIsValid wraps MEOS C function index_distance_is_valid.
func IndexDistanceIsValid(bboxtype MeosType, bbox unsafe.Pointer, query unsafe.Pointer) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.index_distance_is_valid(C.MeosType(bboxtype), unsafe.Pointer(bbox), unsafe.Pointer(query))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// IndexDistanceApply wraps MEOS C function index_distance_apply.
func IndexDistanceApply(bboxtype MeosType, bbox unsafe.Pointer, query unsafe.Pointer) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.index_distance_apply(C.MeosType(bboxtype), unsafe.Pointer(bbox), unsafe.Pointer(query))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// EnsureIndexResult wraps MEOS C function ensure_index_result.
func EnsureIndexResult(result *MeosArray) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.ensure_index_result(result._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RtreeCreate wraps MEOS C function rtree_create.
func RtreeCreate(bboxtype MeosType) (_r0 *RTree, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_create(C.MeosType(bboxtype))
	if _err = meosError(); _err != nil {
		return
	}
	return &RTree{_inner: _cret}, nil
}

// SptreeCreate wraps MEOS C function sptree_create.
func SptreeCreate(bboxtype MeosType, kind SPTreeKind) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_create(C.MeosType(bboxtype), C.SPTreeKind(kind))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// RtreeSearchIntl wraps MEOS C function rtree_search_intl.
func RtreeSearchIntl(rtree *RTree, op IndexSearchOp, query unsafe.Pointer) (_r0 int, _r1 *MeosArray, _err error) {
	var _out_result C.MeosArray
	C.meos_errno_reset()
	_cret := C.rtree_search_intl(rtree._inner, C.IndexSearchOp(op), unsafe.Pointer(query), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), &MeosArray{_inner: &_out_result}, nil
}

// SptreeSearchIntl wraps MEOS C function sptree_search_intl.
func SptreeSearchIntl(sptree unsafe.Pointer, op IndexSearchOp, query unsafe.Pointer) (_r0 int, _r1 *MeosArray, _err error) {
	var _out_result C.MeosArray
	C.meos_errno_reset()
	_cret := C.sptree_search_intl((*C.struct_SPTree)(unsafe.Pointer(sptree)), C.IndexSearchOp(op), unsafe.Pointer(query), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), &MeosArray{_inner: &_out_result}, nil
}

// RtreeInsert wraps MEOS C function rtree_insert.
func RtreeInsert(rtree *RTree, bbox unsafe.Pointer, id int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_insert(rtree._inner, unsafe.Pointer(bbox), C.int64_t(id))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RtreeLoad wraps MEOS C function rtree_load.
func RtreeLoad(rtree *RTree, boxes unsafe.Pointer, ids unsafe.Pointer, count int) (_r0 bool, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "RtreeLoad(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.rtree_load(rtree._inner, unsafe.Pointer(boxes), (*C.int64_t)(unsafe.Pointer(ids)), C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RtreeSearch wraps MEOS C function rtree_search.
func RtreeSearch(rtree *RTree, op IndexSearchOp, query unsafe.Pointer) (_r0 int, _r1 *MeosArray, _err error) {
	var _out_result C.MeosArray
	C.meos_errno_reset()
	_cret := C.rtree_search(rtree._inner, C.IndexSearchOp(op), unsafe.Pointer(query), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), &MeosArray{_inner: &_out_result}, nil
}

// RtreeNnCursorOpen wraps MEOS C function rtree_nn_cursor_open.
func RtreeNnCursorOpen(rtree *RTree, query unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_nn_cursor_open(rtree._inner, unsafe.Pointer(query))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SptreeInsert wraps MEOS C function sptree_insert.
func SptreeInsert(sptree unsafe.Pointer, bbox unsafe.Pointer, id int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_insert((*C.struct_SPTree)(unsafe.Pointer(sptree)), unsafe.Pointer(bbox), C.int64_t(id))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SptreeLoad wraps MEOS C function sptree_load.
func SptreeLoad(sptree unsafe.Pointer, boxes unsafe.Pointer, ids unsafe.Pointer, count int) (_r0 bool, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "SptreeLoad(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.sptree_load((*C.struct_SPTree)(unsafe.Pointer(sptree)), unsafe.Pointer(boxes), (*C.int64_t)(unsafe.Pointer(ids)), C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SptreeSearch wraps MEOS C function sptree_search.
func SptreeSearch(sptree unsafe.Pointer, op IndexSearchOp, query unsafe.Pointer) (_r0 int, _r1 *MeosArray, _err error) {
	var _out_result C.MeosArray
	C.meos_errno_reset()
	_cret := C.sptree_search((*C.struct_SPTree)(unsafe.Pointer(sptree)), C.IndexSearchOp(op), unsafe.Pointer(query), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), &MeosArray{_inner: &_out_result}, nil
}

// SptreeNnCursorOpen wraps MEOS C function sptree_nn_cursor_open.
func SptreeNnCursorOpen(sptree unsafe.Pointer, query unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_nn_cursor_open((*C.struct_SPTree)(unsafe.Pointer(sptree)), unsafe.Pointer(query))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// BboxTemporalSplitBoxes wraps MEOS C function bbox_temporal_split_boxes.
func BboxTemporalSplitBoxes(bboxtype MeosType, boxsize uint, temp *Temporal, maxboxes int, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	var _n_maxboxes int32
	if _n_maxboxes, _err = Int32Of(maxboxes, "BboxTemporalSplitBoxes(maxboxes)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.bbox_temporal_split_boxes(C.MeosType(bboxtype), C.size_t(boxsize), temp._inner, C.int(_n_maxboxes), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SpanContains wraps MEOS C function span_contains.
func SpanContains(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_contains(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpanContained wraps MEOS C function span_contained.
func SpanContained(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_contained(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpanOverlaps wraps MEOS C function span_overlaps.
func SpanOverlaps(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_overlaps(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpanSame wraps MEOS C function span_same.
func SpanSame(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_same(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpanAdjacent wraps MEOS C function span_adjacent.
func SpanAdjacent(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_adjacent(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpanContiguous wraps MEOS C function span_contiguous.
func SpanContiguous(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_contiguous(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpanLeft wraps MEOS C function span_left.
func SpanLeft(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_left(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpanLeftGap wraps MEOS C function span_left_gap.
func SpanLeftGap(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_left_gap(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpanRight wraps MEOS C function span_right.
func SpanRight(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_right(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpanOverleft wraps MEOS C function span_overleft.
func SpanOverleft(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_overleft(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpanOverright wraps MEOS C function span_overright.
func SpanOverright(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_overright(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BboxUnionSpanSpan wraps MEOS C function bbox_union_span_span.
func BboxUnionSpanSpan(s1 *Span, s2 *Span) (_r0 *Span, _err error) {
	var _out_result C.Span
	C.meos_errno_reset()
	C.bbox_union_span_span(s1._inner, s2._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: &_out_result}, nil
}

// InterSpanSpan wraps MEOS C function inter_span_span.
func InterSpanSpan(s1 *Span, s2 *Span) (_r0 bool, _r1 *Span, _err error) {
	var _out_result C.Span
	C.meos_errno_reset()
	_cret := C.inter_span_span(s1._inner, s2._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), &Span{_inner: &_out_result}, nil
}

// IntersectionSetValue wraps MEOS C function intersection_set_value.
func IntersectionSetValue(s *Set, value uintptr) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_set_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntersectionSpanValue wraps MEOS C function intersection_span_value.
func IntersectionSpanValue(s *Span, value uintptr) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_span_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntersectionSpansetValue wraps MEOS C function intersection_spanset_value.
func IntersectionSpansetValue(ss *SpanSet, value uintptr) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_spanset_value(ss._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntersectionValueSet wraps MEOS C function intersection_value_set.
func IntersectionValueSet(value uintptr, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_value_set(C.Datum(value), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntersectionValueSpan wraps MEOS C function intersection_value_span.
func IntersectionValueSpan(value uintptr, s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_value_span(C.Datum(value), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntersectionValueSpanset wraps MEOS C function intersection_value_spanset.
func IntersectionValueSpanset(value uintptr, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_value_spanset(C.Datum(value), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MiSpanSpan wraps MEOS C function mi_span_span.
func MiSpanSpan(s1 *Span, s2 *Span) (_r0 int, _r1 *Span, _err error) {
	var _out_result C.Span
	C.meos_errno_reset()
	_cret := C.mi_span_span(s1._inner, s2._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), &Span{_inner: &_out_result}, nil
}

// MinusSetValue wraps MEOS C function minus_set_value.
func MinusSetValue(s *Set, value uintptr) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_set_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// MinusSpanValue wraps MEOS C function minus_span_value.
func MinusSpanValue(s *Span, value uintptr) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_span_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSpansetValue wraps MEOS C function minus_spanset_value.
func MinusSpansetValue(ss *SpanSet, value uintptr) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_spanset_value(ss._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusValueSet wraps MEOS C function minus_value_set.
func MinusValueSet(value uintptr, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_value_set(C.Datum(value), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// MinusValueSpan wraps MEOS C function minus_value_span.
func MinusValueSpan(value uintptr, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_value_span(C.Datum(value), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusValueSpanset wraps MEOS C function minus_value_spanset.
func MinusValueSpanset(value uintptr, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_value_spanset(C.Datum(value), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSetValue wraps MEOS C function union_set_value.
func UnionSetValue(s *Set, value uintptr) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_set_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// UnionSpanValue wraps MEOS C function union_span_value.
func UnionSpanValue(s *Span, value uintptr) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_span_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSpansetValue wraps MEOS C function union_spanset_value.
func UnionSpansetValue(ss *SpanSet, value uintptr) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_spanset_value(ss._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionValueSet wraps MEOS C function union_value_set.
func UnionValueSet(value uintptr, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_value_set(C.Datum(value), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// UnionValueSpan wraps MEOS C function union_value_span.
func UnionValueSpan(value uintptr, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_value_span(C.Datum(value), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionValueSpanset wraps MEOS C function union_value_spanset.
func UnionValueSpanset(value uintptr, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_value_spanset(C.Datum(value), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// DistanceSetSet wraps MEOS C function distance_set_set.
func DistanceSetSet(s1 *Set, s2 *Set) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_set_set(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// DistanceSetSpan wraps MEOS C function distance_set_span.
func DistanceSetSpan(set *Set, s *Span) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_set_span(set._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// DistanceSetSpanset wraps MEOS C function distance_set_spanset.
func DistanceSetSpanset(set *Set, ss *SpanSet) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_set_spanset(set._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// DistanceSetValue wraps MEOS C function distance_set_value.
func DistanceSetValue(s *Set, value uintptr) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_set_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// DistanceSpanSpan wraps MEOS C function distance_span_span.
func DistanceSpanSpan(s1 *Span, s2 *Span) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_span_span(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// DistanceSpanValue wraps MEOS C function distance_span_value.
func DistanceSpanValue(s *Span, value uintptr) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_span_value(s._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// DistanceSpansetSpan wraps MEOS C function distance_spanset_span.
func DistanceSpansetSpan(ss *SpanSet, s *Span) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_spanset_span(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// DistanceSpansetSpanset wraps MEOS C function distance_spanset_spanset.
func DistanceSpansetSpanset(ss1 *SpanSet, ss2 *SpanSet) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_spanset_spanset(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// DistanceSpansetValue wraps MEOS C function distance_spanset_value.
func DistanceSpansetValue(ss *SpanSet, value uintptr) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_spanset_value(ss._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// DistanceValueValue wraps MEOS C function distance_value_value.
func DistanceValueValue(l uintptr, r uintptr, basetype MeosType) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_value_value(C.Datum(l), C.Datum(r), C.MeosType(basetype))
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// SpanbaseExtentTransfn wraps MEOS C function spanbase_extent_transfn.
func SpanbaseExtentTransfn(state *Span, value uintptr, basetype MeosType) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.spanbase_extent_transfn(state.Inner(), C.Datum(value), C.MeosType(basetype))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// ValueUnionTransfn wraps MEOS C function value_union_transfn.
func ValueUnionTransfn(state *Set, value uintptr, basetype MeosType) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.value_union_transfn(state.Inner(), C.Datum(value), C.MeosType(basetype))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// NumberTstzspanToTBOX wraps MEOS C function number_tstzspan_to_tbox.
func NumberTstzspanToTBOX(d uintptr, basetype MeosType, s *Span) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.number_tstzspan_to_tbox(C.Datum(d), C.MeosType(basetype), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// NumberTimestamptzToTBOX wraps MEOS C function number_timestamptz_to_tbox.
func NumberTimestamptzToTBOX(d uintptr, basetype MeosType, t int64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.number_timestamptz_to_tbox(C.Datum(d), C.MeosType(basetype), C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXSet wraps MEOS C function tbox_set.
func TBOXSet(s *Span, p *Span) (_r0 *TBox, _err error) {
	var _out_bbox C.TBox
	C.meos_errno_reset()
	C.tbox_set(s._inner, p._inner, &_out_bbox)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: &_out_bbox}, nil
}

// FloatSetTBOX wraps MEOS C function float_set_tbox.
func FloatSetTBOX(d float64) (_r0 *TBox, _err error) {
	var _out_bbox C.TBox
	C.meos_errno_reset()
	C.float_set_tbox(C.double(d), &_out_bbox)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: &_out_bbox}, nil
}

// IntSetTBOX wraps MEOS C function int_set_tbox.
func IntSetTBOX(i int) (_r0 *TBox, _err error) {
	var _n_i int32
	if _n_i, _err = Int32Of(i, "IntSetTBOX(i)"); _err != nil {
		return
	}
	var _out_bbox C.TBox
	C.meos_errno_reset()
	C.int_set_tbox(C.int(_n_i), &_out_bbox)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: &_out_bbox}, nil
}

// NumberSetTBOX wraps MEOS C function number_set_tbox.
func NumberSetTBOX(d uintptr, basetype MeosType) (_r0 *TBox, _err error) {
	var _out_bbox C.TBox
	C.meos_errno_reset()
	C.number_set_tbox(C.Datum(d), C.MeosType(basetype), &_out_bbox)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: &_out_bbox}, nil
}

// NumberTBOX wraps MEOS C function number_tbox.
func NumberTBOX(value uintptr, basetype MeosType) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.number_tbox(C.Datum(value), C.MeosType(basetype))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// NumsetSetTBOX wraps MEOS C function numset_set_tbox.
func NumsetSetTBOX(s *Set) (_r0 *TBox, _err error) {
	var _out_bbox C.TBox
	C.meos_errno_reset()
	C.numset_set_tbox(s._inner, &_out_bbox)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: &_out_bbox}, nil
}

// NumspanSetTBOX wraps MEOS C function numspan_set_tbox.
func NumspanSetTBOX(span *Span) (_r0 *TBox, _err error) {
	var _out_bbox C.TBox
	C.meos_errno_reset()
	C.numspan_set_tbox(span._inner, &_out_bbox)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: &_out_bbox}, nil
}

// TimestamptzSetTBOX wraps MEOS C function timestamptz_set_tbox.
func TimestamptzSetTBOX(t int64) (_r0 *TBox, _err error) {
	var _out_bbox C.TBox
	C.meos_errno_reset()
	C.timestamptz_set_tbox(C.TimestampTz(t), &_out_bbox)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: &_out_bbox}, nil
}

// TstzsetSetTBOX wraps MEOS C function tstzset_set_tbox.
func TstzsetSetTBOX(s *Set) (_r0 *TBox, _err error) {
	var _out_bbox C.TBox
	C.meos_errno_reset()
	C.tstzset_set_tbox(s._inner, &_out_bbox)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: &_out_bbox}, nil
}

// TstzspanSetTBOX wraps MEOS C function tstzspan_set_tbox.
func TstzspanSetTBOX(s *Span) (_r0 *TBox, _err error) {
	var _out_bbox C.TBox
	C.meos_errno_reset()
	C.tstzspan_set_tbox(s._inner, &_out_bbox)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: &_out_bbox}, nil
}

// TstzspansetSetTBOX wraps MEOS C function tstzspanset_set_tbox.
func TstzspansetSetTBOX(ss *SpanSet) (_r0 *TBox, _err error) {
	var _out_bbox C.TBox
	C.meos_errno_reset()
	C.tstzspanset_set_tbox(ss._inner, &_out_bbox)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: &_out_bbox}, nil
}

// TBOXShiftScaleTimeIntl wraps MEOS C function tbox_shift_scale_time_intl.
func TBOXShiftScaleTimeIntl(bbox *TBox, shift *Interval, duration *Interval) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_shift_scale_time_intl(bbox._inner, shift._inner, duration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXShiftScaleValue wraps MEOS C function tbox_shift_scale_value.
func TBOXShiftScaleValue(bbox *TBox, shift uintptr, width uintptr, hasshift bool, haswidth bool) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_shift_scale_value(bbox._inner, C.Datum(shift), C.Datum(width), C.bool(hasshift), C.bool(haswidth))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXExpand wraps MEOS C function tbox_expand.
func TBOXExpand(box1 *TBox, box2 *TBox) (_err error) {
	C.meos_errno_reset()
	C.tbox_expand(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// TBOXContains wraps MEOS C function tbox_contains.
func TBOXContains(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_contains(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXContained wraps MEOS C function tbox_contained.
func TBOXContained(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_contained(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXOverlaps wraps MEOS C function tbox_overlaps.
func TBOXOverlaps(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_overlaps(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXSame wraps MEOS C function tbox_same.
func TBOXSame(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_same(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXAdjacent wraps MEOS C function tbox_adjacent.
func TBOXAdjacent(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_adjacent(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXContiguous wraps MEOS C function tbox_contiguous.
func TBOXContiguous(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_contiguous(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXLeft wraps MEOS C function tbox_left.
func TBOXLeft(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_left(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXRight wraps MEOS C function tbox_right.
func TBOXRight(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_right(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXOverleft wraps MEOS C function tbox_overleft.
func TBOXOverleft(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_overleft(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXOverright wraps MEOS C function tbox_overright.
func TBOXOverright(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_overright(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXBefore wraps MEOS C function tbox_before.
func TBOXBefore(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_before(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXAfter wraps MEOS C function tbox_after.
func TBOXAfter(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_after(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXOverbefore wraps MEOS C function tbox_overbefore.
func TBOXOverbefore(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_overbefore(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXOverafter wraps MEOS C function tbox_overafter.
func TBOXOverafter(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_overafter(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// InterTBOXTBOX wraps MEOS C function inter_tbox_tbox.
func InterTBOXTBOX(box1 *TBox, box2 *TBox) (_r0 bool, _r1 *TBox, _err error) {
	var _out_result C.TBox
	C.meos_errno_reset()
	_cret := C.inter_tbox_tbox(box1._inner, box2._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), &TBox{_inner: &_out_result}, nil
}

// TBOXSortkeyIntl wraps MEOS C function tbox_sortkey_intl.
func TBOXSortkeyIntl(bbox *TBox, size unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_sortkey_intl(bbox._inner, (*C.size_t)(unsafe.Pointer(size)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TboolinstIn wraps MEOS C function tboolinst_in.
func TboolinstIn(str string) (_r0 *TInstant, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tboolinst_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TboolseqIn wraps MEOS C function tboolseq_in.
func TboolseqIn(str string, interp InterpType) (_r0 *TSequence, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tboolseq_in(_c_str, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TboolseqsetIn wraps MEOS C function tboolseqset_in.
func TboolseqsetIn(str string) (_r0 *TSequenceSet, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tboolseqset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TemporalIn wraps MEOS C function temporal_in.
func TemporalIn(str string, temptype MeosType) (_r0 *Temporal, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.temporal_in(_c_str, C.MeosType(temptype))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatinstIn wraps MEOS C function tfloatinst_in.
func TfloatinstIn(str string) (_r0 *TInstant, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tfloatinst_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TfloatseqIn wraps MEOS C function tfloatseq_in.
func TfloatseqIn(str string, interp InterpType) (_r0 *TSequence, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tfloatseq_in(_c_str, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TfloatseqsetIn wraps MEOS C function tfloatseqset_in.
func TfloatseqsetIn(str string) (_r0 *TSequenceSet, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tfloatseqset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TinstantIn wraps MEOS C function tinstant_in.
func TinstantIn(str string, temptype MeosType) (_r0 *TInstant, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tinstant_in(_c_str, C.MeosType(temptype))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TinstantOut wraps MEOS C function tinstant_out.
func TinstantOut(inst *TInstant, maxdd int) (_r0 string, _err error) {
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "TinstantOut(maxdd)"); _err != nil {
		return
	}
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.tinstant_out(inst._inner, C.int(_n_maxdd), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// TbigintinstIn wraps MEOS C function tbigintinst_in.
func TbigintinstIn(str string) (_r0 *TInstant, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tbigintinst_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TbigintseqIn wraps MEOS C function tbigintseq_in.
func TbigintseqIn(str string, interp InterpType) (_r0 *TSequence, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tbigintseq_in(_c_str, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TbigintseqsetIn wraps MEOS C function tbigintseqset_in.
func TbigintseqsetIn(str string) (_r0 *TSequenceSet, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tbigintseqset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TintinstIn wraps MEOS C function tintinst_in.
func TintinstIn(str string) (_r0 *TInstant, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tintinst_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TintseqIn wraps MEOS C function tintseq_in.
func TintseqIn(str string, interp InterpType) (_r0 *TSequence, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tintseq_in(_c_str, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TintseqsetIn wraps MEOS C function tintseqset_in.
func TintseqsetIn(str string) (_r0 *TSequenceSet, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tintseqset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequenceIn wraps MEOS C function tsequence_in.
func TsequenceIn(str string, temptype MeosType, interp InterpType) (_r0 *TSequence, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tsequence_in(_c_str, C.MeosType(temptype), C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TsequenceOut wraps MEOS C function tsequence_out.
func TsequenceOut(seq *TSequence, maxdd int) (_r0 string, _err error) {
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "TsequenceOut(maxdd)"); _err != nil {
		return
	}
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.tsequence_out(seq._inner, C.int(_n_maxdd), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// TsequencesetIn wraps MEOS C function tsequenceset_in.
func TsequencesetIn(str string, temptype MeosType, interp InterpType) (_r0 *TSequenceSet, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tsequenceset_in(_c_str, C.MeosType(temptype), C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetOut wraps MEOS C function tsequenceset_out.
func TsequencesetOut(ss *TSequenceSet, maxdd int) (_r0 string, _err error) {
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "TsequencesetOut(maxdd)"); _err != nil {
		return
	}
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.tsequenceset_out(ss._inner, C.int(_n_maxdd), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// TtextinstIn wraps MEOS C function ttextinst_in.
func TtextinstIn(str string) (_r0 *TInstant, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.ttextinst_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TtextseqIn wraps MEOS C function ttextseq_in.
func TtextseqIn(str string, interp InterpType) (_r0 *TSequence, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.ttextseq_in(_c_str, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TtextseqsetIn wraps MEOS C function ttextseqset_in.
func TtextseqsetIn(str string) (_r0 *TSequenceSet, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.ttextseqset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TemporalFromMFJSON wraps MEOS C function temporal_from_mfjson.
func TemporalFromMFJSON(mfjson string, temptype MeosType) (_r0 *Temporal, _err error) {
	_c_mfjson := C.CString(mfjson)
	defer C.free(unsafe.Pointer(_c_mfjson))
	C.meos_errno_reset()
	_cret := C.temporal_from_mfjson(_c_mfjson, C.MeosType(temptype))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalFromBaseTemp wraps MEOS C function temporal_from_base_temp.
func TemporalFromBaseTemp(value uintptr, temptype MeosType, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_from_base_temp(C.Datum(value), C.MeosType(temptype), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TinstantCopy wraps MEOS C function tinstant_copy.
func TinstantCopy(inst *TInstant) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_copy(inst._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TinstantMake wraps MEOS C function tinstant_make.
func TinstantMake(value uintptr, temptype MeosType, t int64) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_make(C.Datum(value), C.MeosType(temptype), C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TinstantMakeIntl wraps MEOS C function tinstant_make_intl.
func TinstantMakeIntl(value uintptr, temptype MeosType, t int64) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_make_intl(C.Datum(value), C.MeosType(temptype), C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TinstantMakeFree wraps MEOS C function tinstant_make_free.
func TinstantMakeFree(value uintptr, temptype MeosType, t int64) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_make_free(C.Datum(value), C.MeosType(temptype), C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TsequenceCopy wraps MEOS C function tsequence_copy.
func TsequenceCopy(seq *TSequence) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_copy(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TsequenceDerivative wraps MEOS C function tsequence_derivative.
func TsequenceDerivative(seq *TSequence, spheroid bool) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_derivative(seq._inner, C.bool(spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TsequenceFromBaseTemp wraps MEOS C function tsequence_from_base_temp.
func TsequenceFromBaseTemp(value uintptr, temptype MeosType, seq *TSequence) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_from_base_temp(C.Datum(value), C.MeosType(temptype), seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TsequenceFromBaseTstzset wraps MEOS C function tsequence_from_base_tstzset.
func TsequenceFromBaseTstzset(value uintptr, temptype MeosType, s *Set) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_from_base_tstzset(C.Datum(value), C.MeosType(temptype), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TsequenceFromBaseTstzspan wraps MEOS C function tsequence_from_base_tstzspan.
func TsequenceFromBaseTstzspan(value uintptr, temptype MeosType, s *Span, interp InterpType) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_from_base_tstzspan(C.Datum(value), C.MeosType(temptype), s._inner, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TsequenceMakeExp wraps MEOS C function tsequence_make_exp.
func TsequenceMakeExp(instants unsafe.Pointer, count int, maxcount int, lower_inc bool, upper_inc bool, interp InterpType, normalize bool) (_r0 *TSequence, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TsequenceMakeExp(count)"); _err != nil {
		return
	}
	var _n_maxcount int32
	if _n_maxcount, _err = Int32Of(maxcount, "TsequenceMakeExp(maxcount)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tsequence_make_exp((**C.TInstant)(unsafe.Pointer(instants)), C.int(_n_count), C.int(_n_maxcount), C.bool(lower_inc), C.bool(upper_inc), C.interpType(interp), C.bool(normalize))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TsequenceMakeFree wraps MEOS C function tsequence_make_free.
func TsequenceMakeFree(instants unsafe.Pointer, count int, lower_inc bool, upper_inc bool, interp InterpType, normalize bool) (_r0 *TSequence, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TsequenceMakeFree(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tsequence_make_free((**C.TInstant)(unsafe.Pointer(instants)), C.int(_n_count), C.bool(lower_inc), C.bool(upper_inc), C.interpType(interp), C.bool(normalize))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TsequencesetCopy wraps MEOS C function tsequenceset_copy.
func TsequencesetCopy(ss *TSequenceSet) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_copy(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetDerivative wraps MEOS C function tsequenceset_derivative.
func TsequencesetDerivative(ss *TSequenceSet, spheroid bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_derivative(ss._inner, C.bool(spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TseqsetarrToTseqset wraps MEOS C function tseqsetarr_to_tseqset.
func TseqsetarrToTseqset(seqsets unsafe.Pointer, count int, totalseqs int) (_r0 *TSequenceSet, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TseqsetarrToTseqset(count)"); _err != nil {
		return
	}
	var _n_totalseqs int32
	if _n_totalseqs, _err = Int32Of(totalseqs, "TseqsetarrToTseqset(totalseqs)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tseqsetarr_to_tseqset((**C.TSequenceSet)(unsafe.Pointer(seqsets)), C.int(_n_count), C.int(_n_totalseqs))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetFromBaseTemp wraps MEOS C function tsequenceset_from_base_temp.
func TsequencesetFromBaseTemp(value uintptr, temptype MeosType, ss *TSequenceSet) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_from_base_temp(C.Datum(value), C.MeosType(temptype), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetFromBaseTstzspanset wraps MEOS C function tsequenceset_from_base_tstzspanset.
func TsequencesetFromBaseTstzspanset(value uintptr, temptype MeosType, ss *SpanSet, interp InterpType) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_from_base_tstzspanset(C.Datum(value), C.MeosType(temptype), ss._inner, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetMakeExp wraps MEOS C function tsequenceset_make_exp.
func TsequencesetMakeExp(sequences unsafe.Pointer, count int, maxcount int, normalize bool) (_r0 *TSequenceSet, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TsequencesetMakeExp(count)"); _err != nil {
		return
	}
	var _n_maxcount int32
	if _n_maxcount, _err = Int32Of(maxcount, "TsequencesetMakeExp(maxcount)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tsequenceset_make_exp((**C.TSequence)(unsafe.Pointer(sequences)), C.int(_n_count), C.int(_n_maxcount), C.bool(normalize))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetMakeFree wraps MEOS C function tsequenceset_make_free.
func TsequencesetMakeFree(sequences unsafe.Pointer, count int, normalize bool) (_r0 *TSequenceSet, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TsequencesetMakeFree(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tsequenceset_make_free((**C.TSequence)(unsafe.Pointer(sequences)), C.int(_n_count), C.bool(normalize))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TemporalSetTstzspan wraps MEOS C function temporal_set_tstzspan.
func TemporalSetTstzspan(temp *Temporal) (_r0 *Span, _err error) {
	var _out_s C.Span
	C.meos_errno_reset()
	C.temporal_set_tstzspan(temp._inner, &_out_s)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: &_out_s}, nil
}

// TinstantSetTstzspan wraps MEOS C function tinstant_set_tstzspan.
func TinstantSetTstzspan(inst *TInstant) (_r0 *Span, _err error) {
	var _out_s C.Span
	C.meos_errno_reset()
	C.tinstant_set_tstzspan(inst._inner, &_out_s)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: &_out_s}, nil
}

// TnumberSetTBOX wraps MEOS C function tnumber_set_tbox.
func TnumberSetTBOX(temp *Temporal) (_r0 *TBox, _err error) {
	var _out_bbox C.TBox
	C.meos_errno_reset()
	C.tnumber_set_tbox(temp._inner, &_out_bbox)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: &_out_bbox}, nil
}

// TnumberinstSetTBOX wraps MEOS C function tnumberinst_set_tbox.
func TnumberinstSetTBOX(inst *TInstant) (_r0 *TBox, _err error) {
	var _out_bbox C.TBox
	C.meos_errno_reset()
	C.tnumberinst_set_tbox(inst._inner, &_out_bbox)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: &_out_bbox}, nil
}

// TnumberseqSetTBOX wraps MEOS C function tnumberseq_set_tbox.
func TnumberseqSetTBOX(seq *TSequence) (_r0 *TBox, _err error) {
	var _out_bbox C.TBox
	C.meos_errno_reset()
	C.tnumberseq_set_tbox(seq._inner, &_out_bbox)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: &_out_bbox}, nil
}

// TnumberseqsetSetTBOX wraps MEOS C function tnumberseqset_set_tbox.
func TnumberseqsetSetTBOX(ss *TSequenceSet) (_r0 *TBox, _err error) {
	var _out_bbox C.TBox
	C.meos_errno_reset()
	C.tnumberseqset_set_tbox(ss._inner, &_out_bbox)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: &_out_bbox}, nil
}

// TsequenceSetTstzspan wraps MEOS C function tsequence_set_tstzspan.
func TsequenceSetTstzspan(seq *TSequence) (_r0 *Span, _err error) {
	var _out_s C.Span
	C.meos_errno_reset()
	C.tsequence_set_tstzspan(seq._inner, &_out_s)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: &_out_s}, nil
}

// TsequencesetSetTstzspan wraps MEOS C function tsequenceset_set_tstzspan.
func TsequencesetSetTstzspan(ss *TSequenceSet) (_r0 *Span, _err error) {
	var _out_s C.Span
	C.meos_errno_reset()
	C.tsequenceset_set_tstzspan(ss._inner, &_out_s)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: &_out_s}, nil
}

// TinstantSpans wraps MEOS C function tinstant_spans.
func TinstantSpans(inst *TInstant) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_spans(inst._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TsequenceSpans wraps MEOS C function tsequence_spans.
func TsequenceSpans(seq *TSequence, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_spans(seq._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TsequencesetSpans wraps MEOS C function tsequenceset_spans.
func TsequencesetSpans(ss *TSequenceSet, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_spans(ss._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TsequenceSplitNSpans wraps MEOS C function tsequence_split_n_spans.
func TsequenceSplitNSpans(seq *TSequence, span_count int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_span_count int32
	if _n_span_count, _err = Int32Of(span_count, "TsequenceSplitNSpans(span_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tsequence_split_n_spans(seq._inner, C.int(_n_span_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TsequencesetSplitNSpans wraps MEOS C function tsequenceset_split_n_spans.
func TsequencesetSplitNSpans(ss *TSequenceSet, span_count int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_span_count int32
	if _n_span_count, _err = Int32Of(span_count, "TsequencesetSplitNSpans(span_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tsequenceset_split_n_spans(ss._inner, C.int(_n_span_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TsequenceSplitEachNSpans wraps MEOS C function tsequence_split_each_n_spans.
func TsequenceSplitEachNSpans(seq *TSequence, elem_count int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_elem_count int32
	if _n_elem_count, _err = Int32Of(elem_count, "TsequenceSplitEachNSpans(elem_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tsequence_split_each_n_spans(seq._inner, C.int(_n_elem_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TsequencesetSplitEachNSpans wraps MEOS C function tsequenceset_split_each_n_spans.
func TsequencesetSplitEachNSpans(ss *TSequenceSet, elem_count int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_elem_count int32
	if _n_elem_count, _err = Int32Of(elem_count, "TsequencesetSplitEachNSpans(elem_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tsequenceset_split_each_n_spans(ss._inner, C.int(_n_elem_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TnumberinstTboxes wraps MEOS C function tnumberinst_tboxes.
func TnumberinstTboxes(inst *TInstant) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberinst_tboxes(inst._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberseqTboxes wraps MEOS C function tnumberseq_tboxes.
func TnumberseqTboxes(seq *TSequence, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseq_tboxes(seq._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberseqsetTboxes wraps MEOS C function tnumberseqset_tboxes.
func TnumberseqsetTboxes(ss *TSequenceSet, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseqset_tboxes(ss._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberseqSplitNTboxes wraps MEOS C function tnumberseq_split_n_tboxes.
func TnumberseqSplitNTboxes(seq *TSequence, box_count int, count unsafe.Pointer) (_r0 *TBox, _err error) {
	var _n_box_count int32
	if _n_box_count, _err = Int32Of(box_count, "TnumberseqSplitNTboxes(box_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tnumberseq_split_n_tboxes(seq._inner, C.int(_n_box_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberseqsetSplitNTboxes wraps MEOS C function tnumberseqset_split_n_tboxes.
func TnumberseqsetSplitNTboxes(ss *TSequenceSet, box_count int, count unsafe.Pointer) (_r0 *TBox, _err error) {
	var _n_box_count int32
	if _n_box_count, _err = Int32Of(box_count, "TnumberseqsetSplitNTboxes(box_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tnumberseqset_split_n_tboxes(ss._inner, C.int(_n_box_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberseqSplitEachNTboxes wraps MEOS C function tnumberseq_split_each_n_tboxes.
func TnumberseqSplitEachNTboxes(seq *TSequence, elem_count int, count unsafe.Pointer) (_r0 *TBox, _err error) {
	var _n_elem_count int32
	if _n_elem_count, _err = Int32Of(elem_count, "TnumberseqSplitEachNTboxes(elem_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tnumberseq_split_each_n_tboxes(seq._inner, C.int(_n_elem_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberseqsetSplitEachNTboxes wraps MEOS C function tnumberseqset_split_each_n_tboxes.
func TnumberseqsetSplitEachNTboxes(ss *TSequenceSet, elem_count int, count unsafe.Pointer) (_r0 *TBox, _err error) {
	var _n_elem_count int32
	if _n_elem_count, _err = Int32Of(elem_count, "TnumberseqsetSplitEachNTboxes(elem_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tnumberseqset_split_each_n_tboxes(ss._inner, C.int(_n_elem_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TemporalSpansIntl wraps MEOS C function temporal_spans_intl.
func TemporalSpansIntl(temp *Temporal, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_spans_intl(temp._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TemporalSplitNSpansIntl wraps MEOS C function temporal_split_n_spans_intl.
func TemporalSplitNSpansIntl(temp *Temporal, span_count int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_span_count int32
	if _n_span_count, _err = Int32Of(span_count, "TemporalSplitNSpansIntl(span_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.temporal_split_n_spans_intl(temp._inner, C.int(_n_span_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TemporalSplitEachNSpansIntl wraps MEOS C function temporal_split_each_n_spans_intl.
func TemporalSplitEachNSpansIntl(temp *Temporal, elem_count int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_elem_count int32
	if _n_elem_count, _err = Int32Of(elem_count, "TemporalSplitEachNSpansIntl(elem_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.temporal_split_each_n_spans_intl(temp._inner, C.int(_n_elem_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TemporalMergeNSpansIntl wraps MEOS C function temporal_merge_n_spans_intl.
func TemporalMergeNSpansIntl(temp *Temporal, span_count int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_span_count int32
	if _n_span_count, _err = Int32Of(span_count, "TemporalMergeNSpansIntl(span_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.temporal_merge_n_spans_intl(temp._inner, C.int(_n_span_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TemporalMergeEachNSpansIntl wraps MEOS C function temporal_merge_each_n_spans_intl.
func TemporalMergeEachNSpansIntl(temp *Temporal, elem_count int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_elem_count int32
	if _n_elem_count, _err = Int32Of(elem_count, "TemporalMergeEachNSpansIntl(elem_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.temporal_merge_each_n_spans_intl(temp._inner, C.int(_n_elem_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TemporalMergeQuerySpansIntl wraps MEOS C function temporal_merge_query_spans_intl.
func TemporalMergeQuerySpansIntl(temp *Temporal, query *Span, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_merge_query_spans_intl(temp._inner, query._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TnumberTboxesIntl wraps MEOS C function tnumber_tboxes_intl.
func TnumberTboxesIntl(temp *Temporal, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_tboxes_intl(temp._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberSplitNTboxesIntl wraps MEOS C function tnumber_split_n_tboxes_intl.
func TnumberSplitNTboxesIntl(temp *Temporal, box_count int, count unsafe.Pointer) (_r0 *TBox, _err error) {
	var _n_box_count int32
	if _n_box_count, _err = Int32Of(box_count, "TnumberSplitNTboxesIntl(box_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tnumber_split_n_tboxes_intl(temp._inner, C.int(_n_box_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberSplitEachNTboxesIntl wraps MEOS C function tnumber_split_each_n_tboxes_intl.
func TnumberSplitEachNTboxesIntl(temp *Temporal, elem_count int, count unsafe.Pointer) (_r0 *TBox, _err error) {
	var _n_elem_count int32
	if _n_elem_count, _err = Int32Of(elem_count, "TnumberSplitEachNTboxesIntl(elem_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tnumber_split_each_n_tboxes_intl(temp._inner, C.int(_n_elem_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberMergeNTboxesIntl wraps MEOS C function tnumber_merge_n_tboxes_intl.
func TnumberMergeNTboxesIntl(temp *Temporal, box_count int, count unsafe.Pointer) (_r0 *TBox, _err error) {
	var _n_box_count int32
	if _n_box_count, _err = Int32Of(box_count, "TnumberMergeNTboxesIntl(box_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tnumber_merge_n_tboxes_intl(temp._inner, C.int(_n_box_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberMergeEachNTboxesIntl wraps MEOS C function tnumber_merge_each_n_tboxes_intl.
func TnumberMergeEachNTboxesIntl(temp *Temporal, elem_count int, count unsafe.Pointer) (_r0 *TBox, _err error) {
	var _n_elem_count int32
	if _n_elem_count, _err = Int32Of(elem_count, "TnumberMergeEachNTboxesIntl(elem_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tnumber_merge_each_n_tboxes_intl(temp._inner, C.int(_n_elem_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberMergeQueryTboxesIntl wraps MEOS C function tnumber_merge_query_tboxes_intl.
func TnumberMergeQueryTboxesIntl(temp *Temporal, query *TBox, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_merge_query_tboxes_intl(temp._inner, query._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TemporalEndInst wraps MEOS C function temporal_end_inst.
func TemporalEndInst(temp *Temporal) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_end_inst(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TemporalEndValue wraps MEOS C function temporal_end_value.
func TemporalEndValue(temp *Temporal) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_end_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// TemporalInstN wraps MEOS C function temporal_inst_n.
func TemporalInstN(temp *Temporal, n int) (_r0 *TInstant, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "TemporalInstN(n)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.temporal_inst_n(temp._inner, C.int(_n_n))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TemporalInstsP wraps MEOS C function temporal_insts_p.
func TemporalInstsP(temp *Temporal, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_insts_p(temp._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TemporalMaxInstP wraps MEOS C function temporal_max_inst_p.
func TemporalMaxInstP(temp *Temporal) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_max_inst_p(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TemporalMaxValue wraps MEOS C function temporal_max_value.
func TemporalMaxValue(temp *Temporal) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_max_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// TemporalMinInstP wraps MEOS C function temporal_min_inst_p.
func TemporalMinInstP(temp *Temporal) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_min_inst_p(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TemporalMinValue wraps MEOS C function temporal_min_value.
func TemporalMinValue(temp *Temporal) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_min_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// TemporalSequencesP wraps MEOS C function temporal_sequences_p.
func TemporalSequencesP(temp *Temporal, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_sequences_p(temp._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TemporalSetBbox wraps MEOS C function temporal_set_bbox.
func TemporalSetBbox(temp *Temporal, bbox unsafe.Pointer) (_err error) {
	C.meos_errno_reset()
	C.temporal_set_bbox(temp._inner, unsafe.Pointer(bbox))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// TemporalStartInst wraps MEOS C function temporal_start_inst.
func TemporalStartInst(temp *Temporal) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_start_inst(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TemporalStartValue wraps MEOS C function temporal_start_value.
func TemporalStartValue(temp *Temporal) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_start_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// TemporalValuesP wraps MEOS C function temporal_values_p.
func TemporalValuesP(temp *Temporal, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_values_p(temp._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TemporalValueN wraps MEOS C function temporal_value_n.
func TemporalValueN(temp *Temporal, n int) (_r0 bool, _r1 uintptr, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "TemporalValueN(n)"); _err != nil {
		return
	}
	var _out_result C.Datum
	C.meos_errno_reset()
	_cret := C.temporal_value_n(temp._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), uintptr(_out_result), nil
}

// TemporalValues wraps MEOS C function temporal_values.
func TemporalValues(temp *Temporal, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_values(temp._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TinstantHash wraps MEOS C function tinstant_hash.
func TinstantHash(inst *TInstant) (_r0 uint32, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_hash(inst._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uint32(_cret), nil
}

// TinstantHashExtended wraps MEOS C function tinstant_hash_extended.
func TinstantHashExtended(inst *TInstant, seed uint64) (_r0 uint64, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_hash_extended(inst._inner, C.uint64_t(seed))
	if _err = meosError(); _err != nil {
		return
	}
	return uint64(_cret), nil
}

// TinstantInsts wraps MEOS C function tinstant_insts.
func TinstantInsts(inst *TInstant, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_insts(inst._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TinstantSetBbox wraps MEOS C function tinstant_set_bbox.
func TinstantSetBbox(inst *TInstant, bbox unsafe.Pointer) (_err error) {
	C.meos_errno_reset()
	C.tinstant_set_bbox(inst._inner, unsafe.Pointer(bbox))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// TinstantTime wraps MEOS C function tinstant_time.
func TinstantTime(inst *TInstant) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_time(inst._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// TinstantTimestamps wraps MEOS C function tinstant_timestamps.
func TinstantTimestamps(inst *TInstant, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_timestamps(inst._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TinstantValueP wraps MEOS C function tinstant_value_p.
func TinstantValueP(inst *TInstant) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_value_p(inst._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// TinstantValue wraps MEOS C function tinstant_value.
func TinstantValue(inst *TInstant) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_value(inst._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// TinstantValueAtTimestamptz wraps MEOS C function tinstant_value_at_timestamptz.
func TinstantValueAtTimestamptz(inst *TInstant, t int64) (_r0 bool, _r1 uintptr, _err error) {
	var _out_result C.Datum
	C.meos_errno_reset()
	_cret := C.tinstant_value_at_timestamptz(inst._inner, C.TimestampTz(t), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), uintptr(_out_result), nil
}

// TinstantValuesP wraps MEOS C function tinstant_values_p.
func TinstantValuesP(inst *TInstant, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_values_p(inst._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TnumberSetSpan wraps MEOS C function tnumber_set_span.
func TnumberSetSpan(temp *Temporal) (_r0 *Span, _err error) {
	var _out_s C.Span
	C.meos_errno_reset()
	C.tnumber_set_span(temp._inner, &_out_s)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: &_out_s}, nil
}

// TnumberinstValuespans wraps MEOS C function tnumberinst_valuespans.
func TnumberinstValuespans(inst *TInstant) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberinst_valuespans(inst._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// TnumberseqAvgVal wraps MEOS C function tnumberseq_avg_val.
func TnumberseqAvgVal(seq *TSequence) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseq_avg_val(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TnumberseqValuespans wraps MEOS C function tnumberseq_valuespans.
func TnumberseqValuespans(seq *TSequence) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseq_valuespans(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// TnumberseqsetAvgVal wraps MEOS C function tnumberseqset_avg_val.
func TnumberseqsetAvgVal(ss *TSequenceSet) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseqset_avg_val(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TnumberseqsetValuespans wraps MEOS C function tnumberseqset_valuespans.
func TnumberseqsetValuespans(ss *TSequenceSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseqset_valuespans(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// TsequenceDuration wraps MEOS C function tsequence_duration.
func TsequenceDuration(seq *TSequence) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_duration(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// TsequenceEndTimestamptz wraps MEOS C function tsequence_end_timestamptz.
func TsequenceEndTimestamptz(seq *TSequence) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_end_timestamptz(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TsequenceHash wraps MEOS C function tsequence_hash.
func TsequenceHash(seq *TSequence) (_r0 uint32, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_hash(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uint32(_cret), nil
}

// TsequenceHashExtended wraps MEOS C function tsequence_hash_extended.
func TsequenceHashExtended(seq *TSequence, seed uint64) (_r0 uint64, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_hash_extended(seq._inner, C.uint64_t(seed))
	if _err = meosError(); _err != nil {
		return
	}
	return uint64(_cret), nil
}

// TsequenceInstsP wraps MEOS C function tsequence_insts_p.
func TsequenceInstsP(seq *TSequence, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_insts_p(seq._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TsequenceMaxInstP wraps MEOS C function tsequence_max_inst_p.
func TsequenceMaxInstP(seq *TSequence) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_max_inst_p(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TsequenceMaxVal wraps MEOS C function tsequence_max_val.
func TsequenceMaxVal(seq *TSequence) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_max_val(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// TsequenceMinInstP wraps MEOS C function tsequence_min_inst_p.
func TsequenceMinInstP(seq *TSequence) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_min_inst_p(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TsequenceMinVal wraps MEOS C function tsequence_min_val.
func TsequenceMinVal(seq *TSequence) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_min_val(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// TsequenceSegments wraps MEOS C function tsequence_segments.
func TsequenceSegments(seq *TSequence, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_segments(seq._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TsequenceSeqs wraps MEOS C function tsequence_seqs.
func TsequenceSeqs(seq *TSequence, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_seqs(seq._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TsequenceStartTimestamptz wraps MEOS C function tsequence_start_timestamptz.
func TsequenceStartTimestamptz(seq *TSequence) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_start_timestamptz(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TsequenceTime wraps MEOS C function tsequence_time.
func TsequenceTime(seq *TSequence) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_time(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// TsequenceTimestamps wraps MEOS C function tsequence_timestamps.
func TsequenceTimestamps(seq *TSequence, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_timestamps(seq._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TsequenceValueAtTimestamptz wraps MEOS C function tsequence_value_at_timestamptz.
func TsequenceValueAtTimestamptz(seq *TSequence, t int64, strict bool) (_r0 bool, _r1 uintptr, _err error) {
	var _out_result C.Datum
	C.meos_errno_reset()
	_cret := C.tsequence_value_at_timestamptz(seq._inner, C.TimestampTz(t), C.bool(strict), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), uintptr(_out_result), nil
}

// TsequenceValuesP wraps MEOS C function tsequence_values_p.
func TsequenceValuesP(seq *TSequence, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_values_p(seq._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TsequencesetDuration wraps MEOS C function tsequenceset_duration.
func TsequencesetDuration(ss *TSequenceSet, boundspan bool) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_duration(ss._inner, C.bool(boundspan))
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// TsequencesetEndTimestamptz wraps MEOS C function tsequenceset_end_timestamptz.
func TsequencesetEndTimestamptz(ss *TSequenceSet) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_end_timestamptz(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TsequencesetHash wraps MEOS C function tsequenceset_hash.
func TsequencesetHash(ss *TSequenceSet) (_r0 uint32, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_hash(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uint32(_cret), nil
}

// TsequencesetHashExtended wraps MEOS C function tsequenceset_hash_extended.
func TsequencesetHashExtended(ss *TSequenceSet, seed uint64) (_r0 uint64, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_hash_extended(ss._inner, C.uint64_t(seed))
	if _err = meosError(); _err != nil {
		return
	}
	return uint64(_cret), nil
}

// TsequencesetInstN wraps MEOS C function tsequenceset_inst_n.
func TsequencesetInstN(ss *TSequenceSet, n int) (_r0 *TInstant, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "TsequencesetInstN(n)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tsequenceset_inst_n(ss._inner, C.int(_n_n))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TsequencesetInstsP wraps MEOS C function tsequenceset_insts_p.
func TsequencesetInstsP(ss *TSequenceSet, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_insts_p(ss._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TsequencesetMaxInstP wraps MEOS C function tsequenceset_max_inst_p.
func TsequencesetMaxInstP(ss *TSequenceSet) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_max_inst_p(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TsequencesetMaxVal wraps MEOS C function tsequenceset_max_val.
func TsequencesetMaxVal(ss *TSequenceSet) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_max_val(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// TsequencesetMinInstP wraps MEOS C function tsequenceset_min_inst_p.
func TsequencesetMinInstP(ss *TSequenceSet) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_min_inst_p(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TsequencesetMinVal wraps MEOS C function tsequenceset_min_val.
func TsequencesetMinVal(ss *TSequenceSet) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_min_val(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// TsequencesetNumInstants wraps MEOS C function tsequenceset_num_instants.
func TsequencesetNumInstants(ss *TSequenceSet) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_num_instants(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// TsequencesetNumTimestamps wraps MEOS C function tsequenceset_num_timestamps.
func TsequencesetNumTimestamps(ss *TSequenceSet) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_num_timestamps(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// TsequencesetSegments wraps MEOS C function tsequenceset_segments.
func TsequencesetSegments(ss *TSequenceSet, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_segments(ss._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TsequencesetSequencesP wraps MEOS C function tsequenceset_sequences_p.
func TsequencesetSequencesP(ss *TSequenceSet) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_sequences_p(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TsequencesetStartTimestamptz wraps MEOS C function tsequenceset_start_timestamptz.
func TsequencesetStartTimestamptz(ss *TSequenceSet) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_start_timestamptz(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TsequencesetTime wraps MEOS C function tsequenceset_time.
func TsequencesetTime(ss *TSequenceSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_time(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// TsequencesetTimestamptzN wraps MEOS C function tsequenceset_timestamptz_n.
func TsequencesetTimestamptzN(ss *TSequenceSet, n int) (_r0 bool, _r1 int64, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "TsequencesetTimestamptzN(n)"); _err != nil {
		return
	}
	var _out_result C.TimestampTz
	C.meos_errno_reset()
	_cret := C.tsequenceset_timestamptz_n(ss._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int64(_out_result), nil
}

// TsequencesetTimestamps wraps MEOS C function tsequenceset_timestamps.
func TsequencesetTimestamps(ss *TSequenceSet, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_timestamps(ss._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TsequencesetValueAtTimestamptz wraps MEOS C function tsequenceset_value_at_timestamptz.
func TsequencesetValueAtTimestamptz(ss *TSequenceSet, t int64, strict bool) (_r0 bool, _r1 uintptr, _err error) {
	var _out_result C.Datum
	C.meos_errno_reset()
	_cret := C.tsequenceset_value_at_timestamptz(ss._inner, C.TimestampTz(t), C.bool(strict), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), uintptr(_out_result), nil
}

// TsequencesetValueN wraps MEOS C function tsequenceset_value_n.
func TsequencesetValueN(ss *TSequenceSet, n int) (_r0 bool, _r1 uintptr, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "TsequencesetValueN(n)"); _err != nil {
		return
	}
	var _out_result C.Datum
	C.meos_errno_reset()
	_cret := C.tsequenceset_value_n(ss._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), uintptr(_out_result), nil
}

// TsequencesetValueNP wraps MEOS C function tsequenceset_value_n_p.
func TsequencesetValueNP(ss *TSequenceSet, n int) (_r0 bool, _r1 uintptr, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "TsequencesetValueNP(n)"); _err != nil {
		return
	}
	var _out_result C.Datum
	C.meos_errno_reset()
	_cret := C.tsequenceset_value_n_p(ss._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), uintptr(_out_result), nil
}

// TsequencesetValuesP wraps MEOS C function tsequenceset_values_p.
func TsequencesetValuesP(ss *TSequenceSet, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_values_p(ss._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TemporalRestart wraps MEOS C function temporal_restart.
func TemporalRestart(temp *Temporal, count int) (_err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TemporalRestart(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	C.temporal_restart(temp._inner, C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// TemporalTsequence wraps MEOS C function temporal_tsequence.
func TemporalTsequence(temp *Temporal, interp InterpType) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_tsequence(temp._inner, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TemporalTsequenceset wraps MEOS C function temporal_tsequenceset.
func TemporalTsequenceset(temp *Temporal, interp InterpType) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_tsequenceset(temp._inner, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TemporalUnnest wraps MEOS C function temporal_unnest.
func TemporalUnnest(temp *Temporal, values unsafe.Pointer, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_unnest(temp._inner, (**C.Datum)(unsafe.Pointer(values)), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TinstantShiftTime wraps MEOS C function tinstant_shift_time.
func TinstantShiftTime(inst *TInstant, interv *Interval) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_shift_time(inst._inner, interv._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TinstantAsTsequence wraps MEOS C function tinstant_as_tsequence.
func TinstantAsTsequence(inst *TInstant, interp InterpType) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_as_tsequence(inst._inner, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TinstantToTsequenceFree wraps MEOS C function tinstant_to_tsequence_free.
func TinstantToTsequenceFree(inst *TInstant, interp InterpType) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_to_tsequence_free(inst._inner, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TinstantAsTsequenceset wraps MEOS C function tinstant_as_tsequenceset.
func TinstantAsTsequenceset(inst *TInstant, interp InterpType) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_as_tsequenceset(inst._inner, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TemporalShiftScaleTimeIntl wraps MEOS C function temporal_shift_scale_time_intl.
func TemporalShiftScaleTimeIntl(temp *Temporal, shift *Interval, duration *Interval) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_shift_scale_time_intl(temp._inner, shift._inner, duration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TnumberShiftScaleValue wraps MEOS C function tnumber_shift_scale_value.
func TnumberShiftScaleValue(temp *Temporal, shift uintptr, width uintptr, hasshift bool, haswidth bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_shift_scale_value(temp._inner, C.Datum(shift), C.Datum(width), C.bool(hasshift), C.bool(haswidth))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TnumberinstShiftValue wraps MEOS C function tnumberinst_shift_value.
func TnumberinstShiftValue(inst *TInstant, shift uintptr) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberinst_shift_value(inst._inner, C.Datum(shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TnumberseqShiftScaleValue wraps MEOS C function tnumberseq_shift_scale_value.
func TnumberseqShiftScaleValue(seq *TSequence, shift uintptr, width uintptr, hasshift bool, haswidth bool) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseq_shift_scale_value(seq._inner, C.Datum(shift), C.Datum(width), C.bool(hasshift), C.bool(haswidth))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TnumberseqsetShiftScaleValue wraps MEOS C function tnumberseqset_shift_scale_value.
func TnumberseqsetShiftScaleValue(ss *TSequenceSet, start uintptr, width uintptr, hasshift bool, haswidth bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseqset_shift_scale_value(ss._inner, C.Datum(start), C.Datum(width), C.bool(hasshift), C.bool(haswidth))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequenceRestart wraps MEOS C function tsequence_restart.
func TsequenceRestart(seq *TSequence, count int) (_err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TsequenceRestart(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	C.tsequence_restart(seq._inner, C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// TsequenceSetInterp wraps MEOS C function tsequence_set_interp.
func TsequenceSetInterp(seq *TSequence, interp InterpType) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_set_interp(seq._inner, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TsequenceShiftScaleTime wraps MEOS C function tsequence_shift_scale_time.
func TsequenceShiftScaleTime(seq *TSequence, shift *Interval, duration *Interval) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_shift_scale_time(seq._inner, shift._inner, duration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TsequenceSubseq wraps MEOS C function tsequence_subseq.
func TsequenceSubseq(seq *TSequence, origin int, to int, lower_inc bool, upper_inc bool) (_r0 *TSequence, _err error) {
	var _n_origin int32
	if _n_origin, _err = Int32Of(origin, "TsequenceSubseq(origin)"); _err != nil {
		return
	}
	var _n_to int32
	if _n_to, _err = Int32Of(to, "TsequenceSubseq(to)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tsequence_subseq(seq._inner, C.int(_n_origin), C.int(_n_to), C.bool(lower_inc), C.bool(upper_inc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TsequenceAsTinstant wraps MEOS C function tsequence_as_tinstant.
func TsequenceAsTinstant(seq *TSequence) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_as_tinstant(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TsequenceAsTsequenceset wraps MEOS C function tsequence_as_tsequenceset.
func TsequenceAsTsequenceset(seq *TSequence) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_as_tsequenceset(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequenceToTsequencesetFree wraps MEOS C function tsequence_to_tsequenceset_free.
func TsequenceToTsequencesetFree(seq *TSequence) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_to_tsequenceset_free(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequenceToTsequencesetInterp wraps MEOS C function tsequence_to_tsequenceset_interp.
func TsequenceToTsequencesetInterp(seq *TSequence, interp InterpType) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_to_tsequenceset_interp(seq._inner, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetRestart wraps MEOS C function tsequenceset_restart.
func TsequencesetRestart(ss *TSequenceSet, count int) (_err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TsequencesetRestart(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	C.tsequenceset_restart(ss._inner, C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// TsequencesetSetInterp wraps MEOS C function tsequenceset_set_interp.
func TsequencesetSetInterp(ss *TSequenceSet, interp InterpType) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_set_interp(ss._inner, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TsequencesetShiftScaleTime wraps MEOS C function tsequenceset_shift_scale_time.
func TsequencesetShiftScaleTime(ss *TSequenceSet, start *Interval, duration *Interval) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_shift_scale_time(ss._inner, start._inner, duration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetToDiscrete wraps MEOS C function tsequenceset_to_discrete.
func TsequencesetToDiscrete(ss *TSequenceSet) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_to_discrete(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TsequencesetToLinear wraps MEOS C function tsequenceset_to_linear.
func TsequencesetToLinear(ss *TSequenceSet) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_to_linear(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetToStep wraps MEOS C function tsequenceset_to_step.
func TsequencesetToStep(ss *TSequenceSet) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_to_step(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetAsTinstant wraps MEOS C function tsequenceset_as_tinstant.
func TsequencesetAsTinstant(ss *TSequenceSet) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_as_tinstant(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TsequencesetAsTsequence wraps MEOS C function tsequenceset_as_tsequence.
func TsequencesetAsTsequence(ss *TSequenceSet) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_as_tsequence(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TinstantMerge wraps MEOS C function tinstant_merge.
func TinstantMerge(inst1 *TInstant, inst2 *TInstant) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_merge(inst1._inner, inst2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TinstantMergeArray wraps MEOS C function tinstant_merge_array.
func TinstantMergeArray(instants unsafe.Pointer, count int) (_r0 *Temporal, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TinstantMergeArray(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tinstant_merge_array((**C.TInstant)(unsafe.Pointer(instants)), C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TsequenceAppendTinstant wraps MEOS C function tsequence_append_tinstant.
func TsequenceAppendTinstant(seq *TSequence, inst *TInstant, maxdist float64, maxt *Interval, expand bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_append_tinstant(seq._inner, inst._inner, C.double(maxdist), maxt.Inner(), C.bool(expand))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TsequenceAppendTsequence wraps MEOS C function tsequence_append_tsequence.
func TsequenceAppendTsequence(seq1 *TSequence, seq2 *TSequence, expand bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_append_tsequence(seq1._inner, seq2._inner, C.bool(expand))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TsequenceDeleteTimestamptz wraps MEOS C function tsequence_delete_timestamptz.
func TsequenceDeleteTimestamptz(seq *TSequence, t int64, connect bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_delete_timestamptz(seq._inner, C.TimestampTz(t), C.bool(connect))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TsequenceDeleteTstzset wraps MEOS C function tsequence_delete_tstzset.
func TsequenceDeleteTstzset(seq *TSequence, s *Set, connect bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_delete_tstzset(seq._inner, s._inner, C.bool(connect))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TsequenceDeleteTstzspan wraps MEOS C function tsequence_delete_tstzspan.
func TsequenceDeleteTstzspan(seq *TSequence, s *Span, connect bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_delete_tstzspan(seq._inner, s._inner, C.bool(connect))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TsequenceDeleteTstzspanset wraps MEOS C function tsequence_delete_tstzspanset.
func TsequenceDeleteTstzspanset(seq *TSequence, ss *SpanSet, connect bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_delete_tstzspanset(seq._inner, ss._inner, C.bool(connect))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TsequenceInsert wraps MEOS C function tsequence_insert.
func TsequenceInsert(seq1 *TSequence, seq2 *TSequence, connect bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_insert(seq1._inner, seq2._inner, C.bool(connect))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TsequenceMerge wraps MEOS C function tsequence_merge.
func TsequenceMerge(seq1 *TSequence, seq2 *TSequence) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_merge(seq1._inner, seq2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TsequenceMergeArray wraps MEOS C function tsequence_merge_array.
func TsequenceMergeArray(sequences unsafe.Pointer, count int) (_r0 *Temporal, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TsequenceMergeArray(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tsequence_merge_array((**C.TSequence)(unsafe.Pointer(sequences)), C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TsequencesetAppendTinstant wraps MEOS C function tsequenceset_append_tinstant.
func TsequencesetAppendTinstant(ss *TSequenceSet, inst *TInstant, maxdist float64, maxt *Interval, expand bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_append_tinstant(ss._inner, inst._inner, C.double(maxdist), maxt.Inner(), C.bool(expand))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetAppendTsequence wraps MEOS C function tsequenceset_append_tsequence.
func TsequencesetAppendTsequence(ss *TSequenceSet, seq *TSequence, expand bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_append_tsequence(ss._inner, seq._inner, C.bool(expand))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetDeleteTimestamptz wraps MEOS C function tsequenceset_delete_timestamptz.
func TsequencesetDeleteTimestamptz(ss *TSequenceSet, t int64) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_delete_timestamptz(ss._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetDeleteTstzset wraps MEOS C function tsequenceset_delete_tstzset.
func TsequencesetDeleteTstzset(ss *TSequenceSet, s *Set) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_delete_tstzset(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetDeleteTstzspan wraps MEOS C function tsequenceset_delete_tstzspan.
func TsequencesetDeleteTstzspan(ss *TSequenceSet, s *Span) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_delete_tstzspan(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetDeleteTstzspanset wraps MEOS C function tsequenceset_delete_tstzspanset.
func TsequencesetDeleteTstzspanset(ss *TSequenceSet, ps *SpanSet) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_delete_tstzspanset(ss._inner, ps._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetInsert wraps MEOS C function tsequenceset_insert.
func TsequencesetInsert(ss1 *TSequenceSet, ss2 *TSequenceSet) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_insert(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetMerge wraps MEOS C function tsequenceset_merge.
func TsequencesetMerge(ss1 *TSequenceSet, ss2 *TSequenceSet) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_merge(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetMergeArray wraps MEOS C function tsequenceset_merge_array.
func TsequencesetMergeArray(seqsets unsafe.Pointer, count int) (_r0 *TSequenceSet, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TsequencesetMergeArray(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tsequenceset_merge_array((**C.TSequenceSet)(unsafe.Pointer(seqsets)), C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequenceExpandBbox wraps MEOS C function tsequence_expand_bbox.
func TsequenceExpandBbox(seq *TSequence, inst *TInstant) (_err error) {
	C.meos_errno_reset()
	C.tsequence_expand_bbox(seq._inner, inst._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// TsequenceSetBbox wraps MEOS C function tsequence_set_bbox.
func TsequenceSetBbox(seq *TSequence, bbox unsafe.Pointer) (_err error) {
	C.meos_errno_reset()
	C.tsequence_set_bbox(seq._inner, unsafe.Pointer(bbox))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// TsequencesetExpandBbox wraps MEOS C function tsequenceset_expand_bbox.
func TsequencesetExpandBbox(ss *TSequenceSet, seq *TSequence) (_err error) {
	C.meos_errno_reset()
	C.tsequenceset_expand_bbox(ss._inner, seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// TsequencesetSetBbox wraps MEOS C function tsequenceset_set_bbox.
func TsequencesetSetBbox(ss *TSequenceSet, bbox unsafe.Pointer) (_err error) {
	C.meos_errno_reset()
	C.tsequenceset_set_bbox(ss._inner, unsafe.Pointer(bbox))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// TcontseqAfterTimestamptz wraps MEOS C function tcontseq_after_timestamptz.
func TcontseqAfterTimestamptz(seq *TSequence, t int64, strict bool) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tcontseq_after_timestamptz(seq._inner, C.TimestampTz(t), C.bool(strict))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TcontseqBeforeTimestamptz wraps MEOS C function tcontseq_before_timestamptz.
func TcontseqBeforeTimestamptz(seq *TSequence, t int64, strict bool) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tcontseq_before_timestamptz(seq._inner, C.TimestampTz(t), C.bool(strict))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TcontseqRestrictMinmax wraps MEOS C function tcontseq_restrict_minmax.
func TcontseqRestrictMinmax(seq *TSequence, min bool, atfunc bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tcontseq_restrict_minmax(seq._inner, C.bool(min), C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TdiscseqAfterTimestamptz wraps MEOS C function tdiscseq_after_timestamptz.
func TdiscseqAfterTimestamptz(seq *TSequence, t int64, strict bool) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tdiscseq_after_timestamptz(seq._inner, C.TimestampTz(t), C.bool(strict))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TdiscseqBeforeTimestamptz wraps MEOS C function tdiscseq_before_timestamptz.
func TdiscseqBeforeTimestamptz(seq *TSequence, t int64, strict bool) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tdiscseq_before_timestamptz(seq._inner, C.TimestampTz(t), C.bool(strict))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TdiscseqRestrictMinmax wraps MEOS C function tdiscseq_restrict_minmax.
func TdiscseqRestrictMinmax(seq *TSequence, min bool, atfunc bool) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tdiscseq_restrict_minmax(seq._inner, C.bool(min), C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TemporalBboxRestrictSet wraps MEOS C function temporal_bbox_restrict_set.
func TemporalBboxRestrictSet(temp *Temporal, set *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_bbox_restrict_set(temp._inner, set._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TemporalRestrictMinmax wraps MEOS C function temporal_restrict_minmax.
func TemporalRestrictMinmax(temp *Temporal, min bool, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_restrict_minmax(temp._inner, C.bool(min), C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalRestrictTimestamptz wraps MEOS C function temporal_restrict_timestamptz.
func TemporalRestrictTimestamptz(temp *Temporal, t int64, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_restrict_timestamptz(temp._inner, C.TimestampTz(t), C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalRestrictTstzset wraps MEOS C function temporal_restrict_tstzset.
func TemporalRestrictTstzset(temp *Temporal, s *Set, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_restrict_tstzset(temp._inner, s._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalRestrictTstzspan wraps MEOS C function temporal_restrict_tstzspan.
func TemporalRestrictTstzspan(temp *Temporal, s *Span, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_restrict_tstzspan(temp._inner, s._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalRestrictTstzspanset wraps MEOS C function temporal_restrict_tstzspanset.
func TemporalRestrictTstzspanset(temp *Temporal, ss *SpanSet, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_restrict_tstzspanset(temp._inner, ss._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalRestrictValue wraps MEOS C function temporal_restrict_value.
func TemporalRestrictValue(temp *Temporal, value uintptr, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_restrict_value(temp._inner, C.Datum(value), C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalRestrictValues wraps MEOS C function temporal_restrict_values.
func TemporalRestrictValues(temp *Temporal, set *Set, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_restrict_values(temp._inner, set._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalValueAtTimestamptz wraps MEOS C function temporal_value_at_timestamptz.
func TemporalValueAtTimestamptz(temp *Temporal, t int64, strict bool) (_r0 bool, _r1 uintptr, _err error) {
	var _out_result C.Datum
	C.meos_errno_reset()
	_cret := C.temporal_value_at_timestamptz(temp._inner, C.TimestampTz(t), C.bool(strict), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), uintptr(_out_result), nil
}

// TinstantAfterTimestamptz wraps MEOS C function tinstant_after_timestamptz.
func TinstantAfterTimestamptz(inst *TInstant, t int64, strict bool) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_after_timestamptz(inst._inner, C.TimestampTz(t), C.bool(strict))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TinstantBeforeTimestamptz wraps MEOS C function tinstant_before_timestamptz.
func TinstantBeforeTimestamptz(inst *TInstant, t int64, strict bool) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_before_timestamptz(inst._inner, C.TimestampTz(t), C.bool(strict))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TinstantRestrictTstzspan wraps MEOS C function tinstant_restrict_tstzspan.
func TinstantRestrictTstzspan(inst *TInstant, period *Span, atfunc bool) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_restrict_tstzspan(inst._inner, period._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TinstantRestrictTstzspanset wraps MEOS C function tinstant_restrict_tstzspanset.
func TinstantRestrictTstzspanset(inst *TInstant, ss *SpanSet, atfunc bool) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_restrict_tstzspanset(inst._inner, ss._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TinstantRestrictTimestamptz wraps MEOS C function tinstant_restrict_timestamptz.
func TinstantRestrictTimestamptz(inst *TInstant, t int64, atfunc bool) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_restrict_timestamptz(inst._inner, C.TimestampTz(t), C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TinstantRestrictTstzset wraps MEOS C function tinstant_restrict_tstzset.
func TinstantRestrictTstzset(inst *TInstant, s *Set, atfunc bool) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_restrict_tstzset(inst._inner, s._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TinstantRestrictValue wraps MEOS C function tinstant_restrict_value.
func TinstantRestrictValue(inst *TInstant, value uintptr, atfunc bool) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_restrict_value(inst._inner, C.Datum(value), C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TinstantRestrictValues wraps MEOS C function tinstant_restrict_values.
func TinstantRestrictValues(inst *TInstant, set *Set, atfunc bool) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_restrict_values(inst._inner, set._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TnumberRestrictSpan wraps MEOS C function tnumber_restrict_span.
func TnumberRestrictSpan(temp *Temporal, span *Span, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_restrict_span(temp._inner, span._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TnumberRestrictSpanset wraps MEOS C function tnumber_restrict_spanset.
func TnumberRestrictSpanset(temp *Temporal, ss *SpanSet, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_restrict_spanset(temp._inner, ss._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TnumberinstRestrictSpan wraps MEOS C function tnumberinst_restrict_span.
func TnumberinstRestrictSpan(inst *TInstant, span *Span, atfunc bool) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberinst_restrict_span(inst._inner, span._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TnumberinstRestrictSpanset wraps MEOS C function tnumberinst_restrict_spanset.
func TnumberinstRestrictSpanset(inst *TInstant, ss *SpanSet, atfunc bool) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberinst_restrict_spanset(inst._inner, ss._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TnumberseqsetRestrictSpan wraps MEOS C function tnumberseqset_restrict_span.
func TnumberseqsetRestrictSpan(ss *TSequenceSet, span *Span, atfunc bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseqset_restrict_span(ss._inner, span._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TnumberseqsetRestrictSpanset wraps MEOS C function tnumberseqset_restrict_spanset.
func TnumberseqsetRestrictSpanset(ss *TSequenceSet, spanset *SpanSet, atfunc bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseqset_restrict_spanset(ss._inner, spanset._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequenceAtTimestamptz wraps MEOS C function tsequence_at_timestamptz.
func TsequenceAtTimestamptz(seq *TSequence, t int64) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_at_timestamptz(seq._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TsequenceRestrictTstzspan wraps MEOS C function tsequence_restrict_tstzspan.
func TsequenceRestrictTstzspan(seq *TSequence, s *Span, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_restrict_tstzspan(seq._inner, s._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TsequenceRestrictTstzspanset wraps MEOS C function tsequence_restrict_tstzspanset.
func TsequenceRestrictTstzspanset(seq *TSequence, ss *SpanSet, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_restrict_tstzspanset(seq._inner, ss._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TsequencesetAfterTimestamptz wraps MEOS C function tsequenceset_after_timestamptz.
func TsequencesetAfterTimestamptz(ss *TSequenceSet, t int64, strict bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_after_timestamptz(ss._inner, C.TimestampTz(t), C.bool(strict))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetBeforeTimestamptz wraps MEOS C function tsequenceset_before_timestamptz.
func TsequencesetBeforeTimestamptz(ss *TSequenceSet, t int64, strict bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_before_timestamptz(ss._inner, C.TimestampTz(t), C.bool(strict))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetRestrictMinmax wraps MEOS C function tsequenceset_restrict_minmax.
func TsequencesetRestrictMinmax(ss *TSequenceSet, min bool, atfunc bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_restrict_minmax(ss._inner, C.bool(min), C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetRestrictTstzspan wraps MEOS C function tsequenceset_restrict_tstzspan.
func TsequencesetRestrictTstzspan(ss *TSequenceSet, s *Span, atfunc bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_restrict_tstzspan(ss._inner, s._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetRestrictTstzspanset wraps MEOS C function tsequenceset_restrict_tstzspanset.
func TsequencesetRestrictTstzspanset(ss *TSequenceSet, ps *SpanSet, atfunc bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_restrict_tstzspanset(ss._inner, ps._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetRestrictTimestamptz wraps MEOS C function tsequenceset_restrict_timestamptz.
func TsequencesetRestrictTimestamptz(ss *TSequenceSet, t int64, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_restrict_timestamptz(ss._inner, C.TimestampTz(t), C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TsequencesetRestrictTstzset wraps MEOS C function tsequenceset_restrict_tstzset.
func TsequencesetRestrictTstzset(ss *TSequenceSet, s *Set, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_restrict_tstzset(ss._inner, s._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TsequencesetRestrictValue wraps MEOS C function tsequenceset_restrict_value.
func TsequencesetRestrictValue(ss *TSequenceSet, value uintptr, atfunc bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_restrict_value(ss._inner, C.Datum(value), C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetRestrictValues wraps MEOS C function tsequenceset_restrict_values.
func TsequencesetRestrictValues(ss *TSequenceSet, s *Set, atfunc bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_restrict_values(ss._inner, s._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TinstantCmp wraps MEOS C function tinstant_cmp.
func TinstantCmp(inst1 *TInstant, inst2 *TInstant) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_cmp(inst1._inner, inst2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// TemporalSortkeyIntl wraps MEOS C function temporal_sortkey_intl.
func TemporalSortkeyIntl(temp *Temporal, size unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_sortkey_intl(temp._inner, (*C.size_t)(unsafe.Pointer(size)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TinstantEq wraps MEOS C function tinstant_eq.
func TinstantEq(inst1 *TInstant, inst2 *TInstant) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_eq(inst1._inner, inst2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TsequenceCmp wraps MEOS C function tsequence_cmp.
func TsequenceCmp(seq1 *TSequence, seq2 *TSequence) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_cmp(seq1._inner, seq2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// TsequenceEq wraps MEOS C function tsequence_eq.
func TsequenceEq(seq1 *TSequence, seq2 *TSequence) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_eq(seq1._inner, seq2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TsequencesetCmp wraps MEOS C function tsequenceset_cmp.
func TsequencesetCmp(ss1 *TSequenceSet, ss2 *TSequenceSet) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_cmp(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// TsequencesetEq wraps MEOS C function tsequenceset_eq.
func TsequencesetEq(ss1 *TSequenceSet, ss2 *TSequenceSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_eq(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AlwaysEqBaseTemporal wraps MEOS C function always_eq_base_temporal.
func AlwaysEqBaseTemporal(value uintptr, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_eq_base_temporal(C.Datum(value), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysEqTemporalBase wraps MEOS C function always_eq_temporal_base.
func AlwaysEqTemporalBase(temp *Temporal, value uintptr) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_eq_temporal_base(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysNeBaseTemporal wraps MEOS C function always_ne_base_temporal.
func AlwaysNeBaseTemporal(value uintptr, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ne_base_temporal(C.Datum(value), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysNeTemporalBase wraps MEOS C function always_ne_temporal_base.
func AlwaysNeTemporalBase(temp *Temporal, value uintptr) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ne_temporal_base(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGeBaseTemporal wraps MEOS C function always_ge_base_temporal.
func AlwaysGeBaseTemporal(value uintptr, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ge_base_temporal(C.Datum(value), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGeTemporalBase wraps MEOS C function always_ge_temporal_base.
func AlwaysGeTemporalBase(temp *Temporal, value uintptr) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ge_temporal_base(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGtBaseTemporal wraps MEOS C function always_gt_base_temporal.
func AlwaysGtBaseTemporal(value uintptr, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_gt_base_temporal(C.Datum(value), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGtTemporalBase wraps MEOS C function always_gt_temporal_base.
func AlwaysGtTemporalBase(temp *Temporal, value uintptr) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_gt_temporal_base(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLeBaseTemporal wraps MEOS C function always_le_base_temporal.
func AlwaysLeBaseTemporal(value uintptr, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_le_base_temporal(C.Datum(value), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLeTemporalBase wraps MEOS C function always_le_temporal_base.
func AlwaysLeTemporalBase(temp *Temporal, value uintptr) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_le_temporal_base(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLtBaseTemporal wraps MEOS C function always_lt_base_temporal.
func AlwaysLtBaseTemporal(value uintptr, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_lt_base_temporal(C.Datum(value), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLtTemporalBase wraps MEOS C function always_lt_temporal_base.
func AlwaysLtTemporalBase(temp *Temporal, value uintptr) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_lt_temporal_base(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverEqBaseTemporal wraps MEOS C function ever_eq_base_temporal.
func EverEqBaseTemporal(value uintptr, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_eq_base_temporal(C.Datum(value), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverEqTemporalBase wraps MEOS C function ever_eq_temporal_base.
func EverEqTemporalBase(temp *Temporal, value uintptr) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_eq_temporal_base(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverNeBaseTemporal wraps MEOS C function ever_ne_base_temporal.
func EverNeBaseTemporal(value uintptr, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ne_base_temporal(C.Datum(value), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverNeTemporalBase wraps MEOS C function ever_ne_temporal_base.
func EverNeTemporalBase(temp *Temporal, value uintptr) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ne_temporal_base(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGeBaseTemporal wraps MEOS C function ever_ge_base_temporal.
func EverGeBaseTemporal(value uintptr, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ge_base_temporal(C.Datum(value), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGeTemporalBase wraps MEOS C function ever_ge_temporal_base.
func EverGeTemporalBase(temp *Temporal, value uintptr) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ge_temporal_base(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGtBaseTemporal wraps MEOS C function ever_gt_base_temporal.
func EverGtBaseTemporal(value uintptr, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_gt_base_temporal(C.Datum(value), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGtTemporalBase wraps MEOS C function ever_gt_temporal_base.
func EverGtTemporalBase(temp *Temporal, value uintptr) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_gt_temporal_base(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLeBaseTemporal wraps MEOS C function ever_le_base_temporal.
func EverLeBaseTemporal(value uintptr, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_le_base_temporal(C.Datum(value), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLeTemporalBase wraps MEOS C function ever_le_temporal_base.
func EverLeTemporalBase(temp *Temporal, value uintptr) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_le_temporal_base(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLtBaseTemporal wraps MEOS C function ever_lt_base_temporal.
func EverLtBaseTemporal(value uintptr, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_lt_base_temporal(C.Datum(value), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLtTemporalBase wraps MEOS C function ever_lt_temporal_base.
func EverLtTemporalBase(temp *Temporal, value uintptr) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_lt_temporal_base(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// TeqBaseTemporal wraps MEOS C function teq_base_temporal.
func TeqBaseTemporal(value uintptr, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.teq_base_temporal(C.Datum(value), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TeqTemporalBase wraps MEOS C function teq_temporal_base.
func TeqTemporalBase(temp *Temporal, value uintptr) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.teq_temporal_base(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TneBaseTemporal wraps MEOS C function tne_base_temporal.
func TneBaseTemporal(value uintptr, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tne_base_temporal(C.Datum(value), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TneTemporalBase wraps MEOS C function tne_temporal_base.
func TneTemporalBase(temp *Temporal, value uintptr) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tne_temporal_base(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TltBaseTemporal wraps MEOS C function tlt_base_temporal.
func TltBaseTemporal(value uintptr, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tlt_base_temporal(C.Datum(value), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TltTemporalBase wraps MEOS C function tlt_temporal_base.
func TltTemporalBase(temp *Temporal, value uintptr) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tlt_temporal_base(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TleBaseTemporal wraps MEOS C function tle_base_temporal.
func TleBaseTemporal(value uintptr, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tle_base_temporal(C.Datum(value), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TleTemporalBase wraps MEOS C function tle_temporal_base.
func TleTemporalBase(temp *Temporal, value uintptr) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tle_temporal_base(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgtBaseTemporal wraps MEOS C function tgt_base_temporal.
func TgtBaseTemporal(value uintptr, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tgt_base_temporal(C.Datum(value), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgtTemporalBase wraps MEOS C function tgt_temporal_base.
func TgtTemporalBase(temp *Temporal, value uintptr) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tgt_temporal_base(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeBaseTemporal wraps MEOS C function tge_base_temporal.
func TgeBaseTemporal(value uintptr, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tge_base_temporal(C.Datum(value), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeTemporalBase wraps MEOS C function tge_temporal_base.
func TgeTemporalBase(temp *Temporal, value uintptr) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tge_temporal_base(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TnumberinstAbs wraps MEOS C function tnumberinst_abs.
func TnumberinstAbs(inst *TInstant) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberinst_abs(inst._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TnumberinstDistance wraps MEOS C function tnumberinst_distance.
func TnumberinstDistance(inst1 *TInstant, inst2 *TInstant) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberinst_distance(inst1._inner, inst2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TnumberseqAbs wraps MEOS C function tnumberseq_abs.
func TnumberseqAbs(seq *TSequence) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseq_abs(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TnumberseqAngularDifference wraps MEOS C function tnumberseq_angular_difference.
func TnumberseqAngularDifference(seq *TSequence) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseq_angular_difference(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TnumberseqDeltaValue wraps MEOS C function tnumberseq_delta_value.
func TnumberseqDeltaValue(seq *TSequence) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseq_delta_value(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TnumberseqsetAbs wraps MEOS C function tnumberseqset_abs.
func TnumberseqsetAbs(ss *TSequenceSet) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseqset_abs(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TnumberseqsetAngularDifference wraps MEOS C function tnumberseqset_angular_difference.
func TnumberseqsetAngularDifference(ss *TSequenceSet) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseqset_angular_difference(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TnumberseqsetDeltaValue wraps MEOS C function tnumberseqset_delta_value.
func TnumberseqsetDeltaValue(ss *TSequenceSet) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseqset_delta_value(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TdistanceTnumberNumber wraps MEOS C function tdistance_tnumber_number.
func TdistanceTnumberNumber(temp *Temporal, value uintptr) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tdistance_tnumber_number(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// NadTBOXTBOXIntl wraps MEOS C function nad_tbox_tbox_intl.
func NadTBOXTBOXIntl(box1 *TBox, box2 *TBox) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_tbox_tbox_intl(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// NadTnumberNumber wraps MEOS C function nad_tnumber_number.
func NadTnumberNumber(temp *Temporal, value uintptr) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_tnumber_number(temp._inner, C.Datum(value))
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// NadTnumberTBOX wraps MEOS C function nad_tnumber_tbox.
func NadTnumberTBOX(temp *Temporal, bbox *TBox) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_tnumber_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// NadNumspanTBOX wraps MEOS C function nad_numspan_tbox.
func NadNumspanTBOX(s *Span, bbox *TBox) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_numspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// NadTnumberNumspan wraps MEOS C function nad_tnumber_numspan.
func NadTnumberNumspan(temp *Temporal, s *Span) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_tnumber_numspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// NadTnumberTnumber wraps MEOS C function nad_tnumber_tnumber.
func NadTnumberTnumber(temp1 *Temporal, temp2 *Temporal) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_tnumber_tnumber(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// TnumberseqIntegral wraps MEOS C function tnumberseq_integral.
func TnumberseqIntegral(seq *TSequence) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseq_integral(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TnumberseqTwavg wraps MEOS C function tnumberseq_twavg.
func TnumberseqTwavg(seq *TSequence) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseq_twavg(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TnumberseqsetIntegral wraps MEOS C function tnumberseqset_integral.
func TnumberseqsetIntegral(ss *TSequenceSet) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseqset_integral(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TnumberseqsetTwavg wraps MEOS C function tnumberseqset_twavg.
func TnumberseqsetTwavg(ss *TSequenceSet) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumberseqset_twavg(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TemporalCompact wraps MEOS C function temporal_compact.
func TemporalCompact(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_compact(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TsequenceCompact wraps MEOS C function tsequence_compact.
func TsequenceCompact(seq *TSequence) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequence_compact(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TsequencesetCompact wraps MEOS C function tsequenceset_compact.
func TsequencesetCompact(ss *TSequenceSet) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tsequenceset_compact(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TemporalSkiplistMake wraps MEOS C function temporal_skiplist_make.
func TemporalSkiplistMake() (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_skiplist_make()
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// SkiplistMake wraps MEOS C function skiplist_make.
func SkiplistMake(key_size uint, value_size uint, comp_fn unsafe.Pointer, merge_fn unsafe.Pointer) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.skiplist_make(C.size_t(key_size), C.size_t(value_size), (*[0]byte)(comp_fn), (*[0]byte)(merge_fn))
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// SkiplistSearch wraps MEOS C function skiplist_search.
func SkiplistSearch(list *SkipList, key unsafe.Pointer, value unsafe.Pointer) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.skiplist_search(list._inner, unsafe.Pointer(key), unsafe.Pointer(value))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// SkiplistSplice wraps MEOS C function skiplist_splice.
func SkiplistSplice(list *SkipList, keys unsafe.Pointer, values unsafe.Pointer, count int, aggfunc unsafe.Pointer, crossings bool, sktype SkipListType) (_err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "SkiplistSplice(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	C.skiplist_splice(list._inner, (*unsafe.Pointer)(unsafe.Pointer(keys)), (*unsafe.Pointer)(unsafe.Pointer(values)), C.int(_n_count), (*[0]byte)(aggfunc), C.bool(crossings), C.SkipListType(sktype))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// TemporalSkiplistSplice wraps MEOS C function temporal_skiplist_splice.
func TemporalSkiplistSplice(list *SkipList, values unsafe.Pointer, count int, aggfunc unsafe.Pointer, crossings bool) (_err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TemporalSkiplistSplice(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	C.temporal_skiplist_splice(list._inner, (*unsafe.Pointer)(unsafe.Pointer(values)), C.int(_n_count), (*[0]byte)(aggfunc), C.bool(crossings))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// SkiplistValues wraps MEOS C function skiplist_values.
func SkiplistValues(list *SkipList) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.skiplist_values(list._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SkiplistKeysValues wraps MEOS C function skiplist_keys_values.
func SkiplistKeysValues(list *SkipList, values unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.skiplist_keys_values(list._inner, (*unsafe.Pointer)(unsafe.Pointer(values)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SkiplistCopy wraps MEOS C function skiplist_copy.
func SkiplistCopy(list *SkipList) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.skiplist_copy(list.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// SpanBins wraps MEOS C function span_bins.
func SpanBins(s *Span, vsize uintptr, vorigin uintptr, border_inc bool, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.span_bins(s._inner, C.Datum(vsize), C.Datum(vorigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SpansetBins wraps MEOS C function spanset_bins.
func SpansetBins(ss *SpanSet, vsize uintptr, vorigin uintptr, border_inc bool, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_bins(ss._inner, C.Datum(vsize), C.Datum(vorigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TemporalTimeBinsIntl wraps MEOS C function temporal_time_bins_intl.
func TemporalTimeBinsIntl(temp *Temporal, duration *Interval, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_time_bins_intl(temp._inner, duration._inner, C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TnumberValueBins wraps MEOS C function tnumber_value_bins.
func TnumberValueBins(temp *Temporal, vsize uintptr, vorigin uintptr, border_inc bool, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_value_bins(temp._inner, C.Datum(vsize), C.Datum(vorigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TnumberValueTimeBoxes wraps MEOS C function tnumber_value_time_boxes.
func TnumberValueTimeBoxes(temp *Temporal, vsize uintptr, duration *Interval, vorigin uintptr, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_value_time_boxes(temp._inner, C.Datum(vsize), duration.Inner(), C.Datum(vorigin), C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberValueSplit wraps MEOS C function tnumber_value_split.
func TnumberValueSplit(temp *Temporal, vsize uintptr, vorigin uintptr, border_inc bool, bins unsafe.Pointer, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_value_split(temp._inner, C.Datum(vsize), C.Datum(vorigin), C.bool(border_inc), (**C.Datum)(unsafe.Pointer(bins)), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TBOXValueTimeTile wraps MEOS C function tbox_value_time_tile.
func TBOXValueTimeTile(value uintptr, t int64, vsize uintptr, duration *Interval, vorigin uintptr, torigin int64, basetype MeosType, spantype MeosType) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_value_time_tile(C.Datum(value), C.TimestampTz(t), C.Datum(vsize), duration._inner, C.Datum(vorigin), C.TimestampTz(torigin), C.MeosType(basetype), C.MeosType(spantype))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXValueTimeTiles wraps MEOS C function tbox_value_time_tiles.
func TBOXValueTimeTiles(bbox *TBox, vsize uintptr, duration *Interval, vorigin uintptr, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_value_time_tiles(bbox._inner, C.Datum(vsize), duration.Inner(), C.Datum(vorigin), C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberValueTimeSplit wraps MEOS C function tnumber_value_time_split.
func TnumberValueTimeSplit(temp *Temporal, vsize uintptr, duration *Interval, vorigin uintptr, torigin int64, border_inc bool, value_bins unsafe.Pointer, time_bins unsafe.Pointer, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_value_time_split(temp._inner, C.Datum(vsize), duration._inner, C.Datum(vorigin), C.TimestampTz(torigin), C.bool(border_inc), (**C.Datum)(unsafe.Pointer(value_bins)), (**C.TimestampTz)(unsafe.Pointer(time_bins)), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}
