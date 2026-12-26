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

// BoolIn wraps MEOS C function bool_in.
func BoolIn(str string) (_r0 bool, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.bool_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BoolOut wraps MEOS C function bool_out.
func BoolOut(b bool) (_r0 string, _err error) {
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.bool_out(C.bool(b), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// Float8Out wraps MEOS C function float8_out.
func Float8Out(num float64, maxdd int) (_r0 string, _err error) {
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "Float8Out(maxdd)"); _err != nil {
		return
	}
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.float8_out(C.double(num), C.int(_n_maxdd), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// DateIn wraps MEOS C function date_in.
func DateIn(str string) (_r0 int32, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.date_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DateOut wraps MEOS C function date_out.
func DateOut(date int32) (_r0 string, _err error) {
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.date_out(C.DateADT(date), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// IntervalCmp wraps MEOS C function interval_cmp.
func IntervalCmp(interv1 *Interval, interv2 *Interval) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.interval_cmp(interv1._inner, interv2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// IntervalIn wraps MEOS C function interval_in.
func IntervalIn(str string, typmod int32) (_r0 *Interval, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.interval_in(_c_str, C.int32_t(typmod))
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// IntervalOut wraps MEOS C function interval_out.
func IntervalOut(interv *Interval) (_r0 string, _err error) {
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.interval_out(interv._inner, &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// TimeIn wraps MEOS C function time_in.
func TimeIn(str string, typmod int32) (_r0 int64, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.time_in(_c_str, C.int32_t(typmod))
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TimeOut wraps MEOS C function time_out.
func TimeOut(time int64) (_r0 string, _err error) {
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.time_out(C.TimeADT(time), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// TimestampIn wraps MEOS C function timestamp_in.
func TimestampIn(str string, typmod int32) (_r0 int64, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.timestamp_in(_c_str, C.int32_t(typmod))
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TimestampOut wraps MEOS C function timestamp_out.
func TimestampOut(ts int64) (_r0 string, _err error) {
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.timestamp_out(C.Timestamp(ts), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// TimestamptzIn wraps MEOS C function timestamptz_in.
func TimestamptzIn(str string, typmod int32) (_r0 int64, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.timestamptz_in(_c_str, C.int32_t(typmod))
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TimestamptzOut wraps MEOS C function timestamptz_out.
func TimestamptzOut(tstz int64) (_r0 string, _err error) {
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.timestamptz_out(C.TimestampTz(tstz), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// CstringToText wraps MEOS C function cstring_to_text.
func CstringToText(str string) (_r0 string, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.cstring_to_text(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return goText(_cret), nil
}

// TextToCstring wraps MEOS C function text_to_cstring.
func TextToCstring(txt string) (_r0 string, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.text_to_cstring(_c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return C.GoString(_cret), nil
}

// TextIn wraps MEOS C function text_in.
func TextIn(str string) (_r0 string, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.text_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return goText(_cret), nil
}

// TextOut wraps MEOS C function text_out.
func TextOut(txt string) (_r0 string, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.text_out(_c_txt, &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// TextCmp wraps MEOS C function text_cmp.
func TextCmp(txt1 string, txt2 string, collid uint32) (_r0 int, _err error) {
	_c_txt1 := cText(txt1)
	defer C.free(unsafe.Pointer(_c_txt1))
	_c_txt2 := cText(txt2)
	defer C.free(unsafe.Pointer(_c_txt2))
	C.meos_errno_reset()
	_cret := C.text_cmp(_c_txt1, _c_txt2, C.Oid(collid))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// TextCopy wraps MEOS C function text_copy.
func TextCopy(txt string) (_r0 string, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.text_copy(_c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return goText(_cret), nil
}

// TextInitcap wraps MEOS C function text_initcap.
func TextInitcap(txt string) (_r0 string, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.text_initcap(_c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return goText(_cret), nil
}

// TextLower wraps MEOS C function text_lower.
func TextLower(txt string) (_r0 string, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.text_lower(_c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return goText(_cret), nil
}

// TextUpper wraps MEOS C function text_upper.
func TextUpper(txt string) (_r0 string, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.text_upper(_c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return goText(_cret), nil
}

// TextcatTextText wraps MEOS C function textcat_text_text.
func TextcatTextText(txt1 string, txt2 string) (_r0 string, _err error) {
	_c_txt1 := cText(txt1)
	defer C.free(unsafe.Pointer(_c_txt1))
	_c_txt2 := cText(txt2)
	defer C.free(unsafe.Pointer(_c_txt2))
	C.meos_errno_reset()
	_cret := C.textcat_text_text(_c_txt1, _c_txt2)
	if _err = meosError(); _err != nil {
		return
	}
	return goText(_cret), nil
}

// MeosInitializeAllocator wraps MEOS C function meos_initialize_allocator.
func MeosInitializeAllocator(malloc_fn unsafe.Pointer, realloc_fn unsafe.Pointer, free_fn unsafe.Pointer) (_err error) {
	C.meos_errno_reset()
	C.meos_initialize_allocator((*[0]byte)(malloc_fn), (*[0]byte)(realloc_fn), (*[0]byte)(free_fn))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosFree wraps MEOS C function meos_free.
func MeosFree(ptr unsafe.Pointer) (_err error) {
	C.meos_errno_reset()
	C.meos_free(unsafe.Pointer(ptr))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosArrayCreate wraps MEOS C function meos_array_create.
func MeosArrayCreate(elem_size int) (_r0 *MeosArray, _err error) {
	var _n_elem_size int32
	if _n_elem_size, _err = Int32Of(elem_size, "MeosArrayCreate(elem_size)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.meos_array_create(C.int(_n_elem_size))
	if _err = meosError(); _err != nil {
		return
	}
	return &MeosArray{_inner: _cret}, nil
}

// MeosArrayAdd wraps MEOS C function meos_array_add.
func MeosArrayAdd(array *MeosArray, value unsafe.Pointer) (_err error) {
	C.meos_errno_reset()
	C.meos_array_add(array._inner, unsafe.Pointer(value))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosArrayGet wraps MEOS C function meos_array_get.
func MeosArrayGet(array *MeosArray, n int) (_r0 unsafe.Pointer, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "MeosArrayGet(n)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.meos_array_get(array._inner, C.int(_n_n))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// MeosArrayCount wraps MEOS C function meos_array_count.
func MeosArrayCount(array *MeosArray) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.meos_array_count(array._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// MeosArrayReset wraps MEOS C function meos_array_reset.
func MeosArrayReset(array *MeosArray) (_err error) {
	C.meos_errno_reset()
	C.meos_array_reset(array._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosArrayResetFree wraps MEOS C function meos_array_reset_free.
func MeosArrayResetFree(array *MeosArray) (_err error) {
	C.meos_errno_reset()
	C.meos_array_reset_free(array._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosArrayDestroy wraps MEOS C function meos_array_destroy.
func MeosArrayDestroy(array *MeosArray) (_err error) {
	C.meos_errno_reset()
	C.meos_array_destroy(array.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosArrayDestroyFree wraps MEOS C function meos_array_destroy_free.
func MeosArrayDestroyFree(array *MeosArray) (_err error) {
	C.meos_errno_reset()
	C.meos_array_destroy_free(array.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosInitializeNoexitErrorHandler wraps MEOS C function meos_initialize_noexit_error_handler.
func MeosInitializeNoexitErrorHandler() (_err error) {
	C.meos_errno_reset()
	C.meos_initialize_noexit_error_handler()
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosInitializeInterruptHandler wraps MEOS C function meos_initialize_interrupt_handler.
func MeosInitializeInterruptHandler(handler unsafe.Pointer) (_err error) {
	C.meos_errno_reset()
	C.meos_initialize_interrupt_handler((*[0]byte)(handler))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// IndexsearchopName wraps MEOS C function indexsearchop_name.
func IndexsearchopName(op IndexSearchOp) (_r0 string, _err error) {
	C.meos_errno_reset()
	_cret := C.indexsearchop_name(C.IndexSearchOp(op))
	if _err = meosError(); _err != nil {
		return
	}
	return C.GoString(_cret), nil
}

// IndexsearchopFromString wraps MEOS C function indexsearchop_from_string.
func IndexsearchopFromString(str string) (_r0 IndexSearchOp, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.indexsearchop_from_string(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return IndexSearchOp(_cret), nil
}

// IndexResultCreate wraps MEOS C function index_result_create.
func IndexResultCreate() (_r0 *MeosArray, _err error) {
	C.meos_errno_reset()
	_cret := C.index_result_create()
	if _err = meosError(); _err != nil {
		return
	}
	return &MeosArray{_inner: _cret}, nil
}

// IndexResultID wraps MEOS C function index_result_id.
func IndexResultID(result *MeosArray, n int) (_r0 bool, _r1 int64, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "IndexResultID(n)"); _err != nil {
		return
	}
	var _out_id C.int64_t
	C.meos_errno_reset()
	_cret := C.index_result_id(result._inner, C.int(_n_n), &_out_id)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int64(_out_id), nil
}

// RtreeCreateIntspan wraps MEOS C function rtree_create_intspan.
func RtreeCreateIntspan() (_r0 *RTree, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_create_intspan()
	if _err = meosError(); _err != nil {
		return
	}
	return &RTree{_inner: _cret}, nil
}

// RtreeCreateBigintspan wraps MEOS C function rtree_create_bigintspan.
func RtreeCreateBigintspan() (_r0 *RTree, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_create_bigintspan()
	if _err = meosError(); _err != nil {
		return
	}
	return &RTree{_inner: _cret}, nil
}

// RtreeCreateFloatspan wraps MEOS C function rtree_create_floatspan.
func RtreeCreateFloatspan() (_r0 *RTree, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_create_floatspan()
	if _err = meosError(); _err != nil {
		return
	}
	return &RTree{_inner: _cret}, nil
}

// RtreeCreateDatespan wraps MEOS C function rtree_create_datespan.
func RtreeCreateDatespan() (_r0 *RTree, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_create_datespan()
	if _err = meosError(); _err != nil {
		return
	}
	return &RTree{_inner: _cret}, nil
}

// RtreeCreateTstzspan wraps MEOS C function rtree_create_tstzspan.
func RtreeCreateTstzspan() (_r0 *RTree, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_create_tstzspan()
	if _err = meosError(); _err != nil {
		return
	}
	return &RTree{_inner: _cret}, nil
}

// RtreeCreateTBOX wraps MEOS C function rtree_create_tbox.
func RtreeCreateTBOX() (_r0 *RTree, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_create_tbox()
	if _err = meosError(); _err != nil {
		return
	}
	return &RTree{_inner: _cret}, nil
}

// RtreeCreateSTBOX wraps MEOS C function rtree_create_stbox.
func RtreeCreateSTBOX() (_r0 *RTree, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_create_stbox()
	if _err = meosError(); _err != nil {
		return
	}
	return &RTree{_inner: _cret}, nil
}

// RtreeFree wraps MEOS C function rtree_free.
func RtreeFree(rtree *RTree) (_err error) {
	C.meos_errno_reset()
	C.rtree_free(rtree._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// RtreeNumEntries wraps MEOS C function rtree_num_entries.
func RtreeNumEntries(rtree *RTree) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_num_entries(rtree._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// RtreeMemSize wraps MEOS C function rtree_mem_size.
func RtreeMemSize(rtree *RTree) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_mem_size(rtree._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// RtreeHeight wraps MEOS C function rtree_height.
func RtreeHeight(rtree *RTree) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_height(rtree._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// RtreeInsertTemporal wraps MEOS C function rtree_insert_temporal.
func RtreeInsertTemporal(rtree *RTree, temp *Temporal, id int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_insert_temporal(rtree._inner, temp._inner, C.int64_t(id))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RtreeInsertTemporalSplit wraps MEOS C function rtree_insert_temporal_split.
func RtreeInsertTemporalSplit(rtree *RTree, temp *Temporal, id int64, maxboxes int) (_r0 bool, _err error) {
	var _n_maxboxes int32
	if _n_maxboxes, _err = Int32Of(maxboxes, "RtreeInsertTemporalSplit(maxboxes)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.rtree_insert_temporal_split(rtree._inner, temp._inner, C.int64_t(id), C.int(_n_maxboxes))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RtreeJoin wraps MEOS C function rtree_join.
func RtreeJoin(rtree1 *RTree, rtree2 *RTree, op IndexSearchOp) (_r0 int, _r1 *MeosArray, _err error) {
	var _out_result C.MeosArray
	C.meos_errno_reset()
	_cret := C.rtree_join(rtree1._inner, rtree2._inner, C.IndexSearchOp(op), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), &MeosArray{_inner: &_out_result}, nil
}

// RtreeSearchTemporal wraps MEOS C function rtree_search_temporal.
func RtreeSearchTemporal(rtree *RTree, op IndexSearchOp, temp *Temporal) (_r0 int, _r1 *MeosArray, _err error) {
	var _out_result C.MeosArray
	C.meos_errno_reset()
	_cret := C.rtree_search_temporal(rtree._inner, C.IndexSearchOp(op), temp._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), &MeosArray{_inner: &_out_result}, nil
}

// RtreeSearchTemporalDedup wraps MEOS C function rtree_search_temporal_dedup.
func RtreeSearchTemporalDedup(rtree *RTree, op IndexSearchOp, temp *Temporal, maxboxes int) (_r0 int, _r1 *MeosArray, _err error) {
	var _n_maxboxes int32
	if _n_maxboxes, _err = Int32Of(maxboxes, "RtreeSearchTemporalDedup(maxboxes)"); _err != nil {
		return
	}
	var _out_result C.MeosArray
	C.meos_errno_reset()
	_cret := C.rtree_search_temporal_dedup(rtree._inner, C.IndexSearchOp(op), temp._inner, C.int(_n_maxboxes), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), &MeosArray{_inner: &_out_result}, nil
}

// RtreeNnCursorNext wraps MEOS C function rtree_nn_cursor_next.
func RtreeNnCursorNext(cursor unsafe.Pointer) (_r0 bool, _r1 int64, _r2 float64, _err error) {
	var _out_id_out C.int64_t
	var _out_dist_out C.double
	C.meos_errno_reset()
	_cret := C.rtree_nn_cursor_next((*C.struct_RTreeNNCursor)(unsafe.Pointer(cursor)), &_out_id_out, &_out_dist_out)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int64(_out_id_out), float64(_out_dist_out), nil
}

// RtreeNnCursorClose wraps MEOS C function rtree_nn_cursor_close.
func RtreeNnCursorClose(cursor unsafe.Pointer) (_err error) {
	C.meos_errno_reset()
	C.rtree_nn_cursor_close((*C.struct_RTreeNNCursor)(unsafe.Pointer(cursor)))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// RtreeInsertSpan wraps MEOS C function rtree_insert_span.
func RtreeInsertSpan(rtree *RTree, bbox *Span, id int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_insert_span(rtree._inner, bbox._inner, C.int64_t(id))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RtreeLoadSpan wraps MEOS C function rtree_load_span.
func RtreeLoadSpan(rtree *RTree, boxes *Span, ids unsafe.Pointer, count int) (_r0 bool, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "RtreeLoadSpan(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.rtree_load_span(rtree._inner, boxes._inner, (*C.int64_t)(unsafe.Pointer(ids)), C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RtreeSearchSpan wraps MEOS C function rtree_search_span.
func RtreeSearchSpan(rtree *RTree, op IndexSearchOp, query *Span) (_r0 int, _r1 *MeosArray, _err error) {
	var _out_result C.MeosArray
	C.meos_errno_reset()
	_cret := C.rtree_search_span(rtree._inner, C.IndexSearchOp(op), query._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), &MeosArray{_inner: &_out_result}, nil
}

// RtreeNnCursorOpenSpan wraps MEOS C function rtree_nn_cursor_open_span.
func RtreeNnCursorOpenSpan(rtree *RTree, query *Span) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_nn_cursor_open_span(rtree._inner, query._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// RtreeInsertTBOX wraps MEOS C function rtree_insert_tbox.
func RtreeInsertTBOX(rtree *RTree, bbox *TBox, id int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_insert_tbox(rtree._inner, bbox._inner, C.int64_t(id))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RtreeLoadTBOX wraps MEOS C function rtree_load_tbox.
func RtreeLoadTBOX(rtree *RTree, boxes *TBox, ids unsafe.Pointer, count int) (_r0 bool, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "RtreeLoadTBOX(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.rtree_load_tbox(rtree._inner, boxes._inner, (*C.int64_t)(unsafe.Pointer(ids)), C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RtreeSearchTBOX wraps MEOS C function rtree_search_tbox.
func RtreeSearchTBOX(rtree *RTree, op IndexSearchOp, query *TBox) (_r0 int, _r1 *MeosArray, _err error) {
	var _out_result C.MeosArray
	C.meos_errno_reset()
	_cret := C.rtree_search_tbox(rtree._inner, C.IndexSearchOp(op), query._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), &MeosArray{_inner: &_out_result}, nil
}

// RtreeNnCursorOpenTBOX wraps MEOS C function rtree_nn_cursor_open_tbox.
func RtreeNnCursorOpenTBOX(rtree *RTree, query *TBox) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_nn_cursor_open_tbox(rtree._inner, query._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// RtreeInsertSTBOX wraps MEOS C function rtree_insert_stbox.
func RtreeInsertSTBOX(rtree *RTree, bbox *STBox, id int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_insert_stbox(rtree._inner, bbox._inner, C.int64_t(id))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RtreeLoadSTBOX wraps MEOS C function rtree_load_stbox.
func RtreeLoadSTBOX(rtree *RTree, boxes *STBox, ids unsafe.Pointer, count int) (_r0 bool, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "RtreeLoadSTBOX(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.rtree_load_stbox(rtree._inner, boxes._inner, (*C.int64_t)(unsafe.Pointer(ids)), C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RtreeSearchSTBOX wraps MEOS C function rtree_search_stbox.
func RtreeSearchSTBOX(rtree *RTree, op IndexSearchOp, query *STBox) (_r0 int, _r1 *MeosArray, _err error) {
	var _out_result C.MeosArray
	C.meos_errno_reset()
	_cret := C.rtree_search_stbox(rtree._inner, C.IndexSearchOp(op), query._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), &MeosArray{_inner: &_out_result}, nil
}

// RtreeNnCursorOpenSTBOX wraps MEOS C function rtree_nn_cursor_open_stbox.
func RtreeNnCursorOpenSTBOX(rtree *RTree, query *STBox) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.rtree_nn_cursor_open_stbox(rtree._inner, query._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SptreekindName wraps MEOS C function sptreekind_name.
func SptreekindName(kind SPTreeKind) (_r0 string, _err error) {
	C.meos_errno_reset()
	_cret := C.sptreekind_name(C.SPTreeKind(kind))
	if _err = meosError(); _err != nil {
		return
	}
	return C.GoString(_cret), nil
}

// SptreekindFromString wraps MEOS C function sptreekind_from_string.
func SptreekindFromString(str string) (_r0 SPTreeKind, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.sptreekind_from_string(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return SPTreeKind(_cret), nil
}

// SptreeCreateIntspan wraps MEOS C function sptree_create_intspan.
func SptreeCreateIntspan(kind SPTreeKind) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_create_intspan(C.SPTreeKind(kind))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SptreeCreateBigintspan wraps MEOS C function sptree_create_bigintspan.
func SptreeCreateBigintspan(kind SPTreeKind) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_create_bigintspan(C.SPTreeKind(kind))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SptreeCreateFloatspan wraps MEOS C function sptree_create_floatspan.
func SptreeCreateFloatspan(kind SPTreeKind) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_create_floatspan(C.SPTreeKind(kind))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SptreeCreateDatespan wraps MEOS C function sptree_create_datespan.
func SptreeCreateDatespan(kind SPTreeKind) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_create_datespan(C.SPTreeKind(kind))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SptreeCreateTstzspan wraps MEOS C function sptree_create_tstzspan.
func SptreeCreateTstzspan(kind SPTreeKind) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_create_tstzspan(C.SPTreeKind(kind))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SptreeCreateTBOX wraps MEOS C function sptree_create_tbox.
func SptreeCreateTBOX(kind SPTreeKind) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_create_tbox(C.SPTreeKind(kind))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SptreeCreateSTBOX wraps MEOS C function sptree_create_stbox.
func SptreeCreateSTBOX(kind SPTreeKind) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_create_stbox(C.SPTreeKind(kind))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SptreeFree wraps MEOS C function sptree_free.
func SptreeFree(sptree unsafe.Pointer) (_err error) {
	C.meos_errno_reset()
	C.sptree_free((*C.struct_SPTree)(unsafe.Pointer(sptree)))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// SptreeNumEntries wraps MEOS C function sptree_num_entries.
func SptreeNumEntries(sptree unsafe.Pointer) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_num_entries((*C.struct_SPTree)(unsafe.Pointer(sptree)))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// SptreeMemSize wraps MEOS C function sptree_mem_size.
func SptreeMemSize(sptree unsafe.Pointer) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_mem_size((*C.struct_SPTree)(unsafe.Pointer(sptree)))
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// SptreeHeight wraps MEOS C function sptree_height.
func SptreeHeight(sptree unsafe.Pointer) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_height((*C.struct_SPTree)(unsafe.Pointer(sptree)))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// SptreeInsertTemporal wraps MEOS C function sptree_insert_temporal.
func SptreeInsertTemporal(sptree unsafe.Pointer, temp *Temporal, id int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_insert_temporal((*C.struct_SPTree)(unsafe.Pointer(sptree)), temp._inner, C.int64_t(id))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SptreeInsertTemporalSplit wraps MEOS C function sptree_insert_temporal_split.
func SptreeInsertTemporalSplit(sptree unsafe.Pointer, temp *Temporal, id int64, maxboxes int) (_r0 bool, _err error) {
	var _n_maxboxes int32
	if _n_maxboxes, _err = Int32Of(maxboxes, "SptreeInsertTemporalSplit(maxboxes)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.sptree_insert_temporal_split((*C.struct_SPTree)(unsafe.Pointer(sptree)), temp._inner, C.int64_t(id), C.int(_n_maxboxes))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SptreeJoin wraps MEOS C function sptree_join.
func SptreeJoin(sptree1 unsafe.Pointer, sptree2 unsafe.Pointer, op IndexSearchOp) (_r0 int, _r1 *MeosArray, _err error) {
	var _out_result C.MeosArray
	C.meos_errno_reset()
	_cret := C.sptree_join((*C.struct_SPTree)(unsafe.Pointer(sptree1)), (*C.struct_SPTree)(unsafe.Pointer(sptree2)), C.IndexSearchOp(op), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), &MeosArray{_inner: &_out_result}, nil
}

// SptreeSearchTemporal wraps MEOS C function sptree_search_temporal.
func SptreeSearchTemporal(sptree unsafe.Pointer, op IndexSearchOp, temp *Temporal) (_r0 int, _r1 *MeosArray, _err error) {
	var _out_result C.MeosArray
	C.meos_errno_reset()
	_cret := C.sptree_search_temporal((*C.struct_SPTree)(unsafe.Pointer(sptree)), C.IndexSearchOp(op), temp._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), &MeosArray{_inner: &_out_result}, nil
}

// SptreeSearchTemporalDedup wraps MEOS C function sptree_search_temporal_dedup.
func SptreeSearchTemporalDedup(sptree unsafe.Pointer, op IndexSearchOp, temp *Temporal, maxboxes int) (_r0 int, _r1 *MeosArray, _err error) {
	var _n_maxboxes int32
	if _n_maxboxes, _err = Int32Of(maxboxes, "SptreeSearchTemporalDedup(maxboxes)"); _err != nil {
		return
	}
	var _out_result C.MeosArray
	C.meos_errno_reset()
	_cret := C.sptree_search_temporal_dedup((*C.struct_SPTree)(unsafe.Pointer(sptree)), C.IndexSearchOp(op), temp._inner, C.int(_n_maxboxes), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), &MeosArray{_inner: &_out_result}, nil
}

// SptreeNnCursorNext wraps MEOS C function sptree_nn_cursor_next.
func SptreeNnCursorNext(cursor unsafe.Pointer) (_r0 bool, _r1 int64, _r2 float64, _err error) {
	var _out_id_out C.int64_t
	var _out_dist_out C.double
	C.meos_errno_reset()
	_cret := C.sptree_nn_cursor_next((*C.struct_SPNNCursor)(unsafe.Pointer(cursor)), &_out_id_out, &_out_dist_out)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int64(_out_id_out), float64(_out_dist_out), nil
}

// SptreeNnCursorClose wraps MEOS C function sptree_nn_cursor_close.
func SptreeNnCursorClose(cursor unsafe.Pointer) (_err error) {
	C.meos_errno_reset()
	C.sptree_nn_cursor_close((*C.struct_SPNNCursor)(unsafe.Pointer(cursor)))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// SptreeInsertSpan wraps MEOS C function sptree_insert_span.
func SptreeInsertSpan(sptree unsafe.Pointer, bbox *Span, id int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_insert_span((*C.struct_SPTree)(unsafe.Pointer(sptree)), bbox._inner, C.int64_t(id))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SptreeLoadSpan wraps MEOS C function sptree_load_span.
func SptreeLoadSpan(sptree unsafe.Pointer, boxes *Span, ids unsafe.Pointer, count int) (_r0 bool, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "SptreeLoadSpan(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.sptree_load_span((*C.struct_SPTree)(unsafe.Pointer(sptree)), boxes._inner, (*C.int64_t)(unsafe.Pointer(ids)), C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SptreeSearchSpan wraps MEOS C function sptree_search_span.
func SptreeSearchSpan(sptree unsafe.Pointer, op IndexSearchOp, query *Span) (_r0 int, _r1 *MeosArray, _err error) {
	var _out_result C.MeosArray
	C.meos_errno_reset()
	_cret := C.sptree_search_span((*C.struct_SPTree)(unsafe.Pointer(sptree)), C.IndexSearchOp(op), query._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), &MeosArray{_inner: &_out_result}, nil
}

// SptreeNnCursorOpenSpan wraps MEOS C function sptree_nn_cursor_open_span.
func SptreeNnCursorOpenSpan(sptree unsafe.Pointer, query *Span) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_nn_cursor_open_span((*C.struct_SPTree)(unsafe.Pointer(sptree)), query._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SptreeInsertTBOX wraps MEOS C function sptree_insert_tbox.
func SptreeInsertTBOX(sptree unsafe.Pointer, bbox *TBox, id int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_insert_tbox((*C.struct_SPTree)(unsafe.Pointer(sptree)), bbox._inner, C.int64_t(id))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SptreeLoadTBOX wraps MEOS C function sptree_load_tbox.
func SptreeLoadTBOX(sptree unsafe.Pointer, boxes *TBox, ids unsafe.Pointer, count int) (_r0 bool, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "SptreeLoadTBOX(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.sptree_load_tbox((*C.struct_SPTree)(unsafe.Pointer(sptree)), boxes._inner, (*C.int64_t)(unsafe.Pointer(ids)), C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SptreeSearchTBOX wraps MEOS C function sptree_search_tbox.
func SptreeSearchTBOX(sptree unsafe.Pointer, op IndexSearchOp, query *TBox) (_r0 int, _r1 *MeosArray, _err error) {
	var _out_result C.MeosArray
	C.meos_errno_reset()
	_cret := C.sptree_search_tbox((*C.struct_SPTree)(unsafe.Pointer(sptree)), C.IndexSearchOp(op), query._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), &MeosArray{_inner: &_out_result}, nil
}

// SptreeNnCursorOpenTBOX wraps MEOS C function sptree_nn_cursor_open_tbox.
func SptreeNnCursorOpenTBOX(sptree unsafe.Pointer, query *TBox) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_nn_cursor_open_tbox((*C.struct_SPTree)(unsafe.Pointer(sptree)), query._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SptreeInsertSTBOX wraps MEOS C function sptree_insert_stbox.
func SptreeInsertSTBOX(sptree unsafe.Pointer, bbox *STBox, id int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_insert_stbox((*C.struct_SPTree)(unsafe.Pointer(sptree)), bbox._inner, C.int64_t(id))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SptreeLoadSTBOX wraps MEOS C function sptree_load_stbox.
func SptreeLoadSTBOX(sptree unsafe.Pointer, boxes *STBox, ids unsafe.Pointer, count int) (_r0 bool, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "SptreeLoadSTBOX(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.sptree_load_stbox((*C.struct_SPTree)(unsafe.Pointer(sptree)), boxes._inner, (*C.int64_t)(unsafe.Pointer(ids)), C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SptreeSearchSTBOX wraps MEOS C function sptree_search_stbox.
func SptreeSearchSTBOX(sptree unsafe.Pointer, op IndexSearchOp, query *STBox) (_r0 int, _r1 *MeosArray, _err error) {
	var _out_result C.MeosArray
	C.meos_errno_reset()
	_cret := C.sptree_search_stbox((*C.struct_SPTree)(unsafe.Pointer(sptree)), C.IndexSearchOp(op), query._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), &MeosArray{_inner: &_out_result}, nil
}

// SptreeNnCursorOpenSTBOX wraps MEOS C function sptree_nn_cursor_open_stbox.
func SptreeNnCursorOpenSTBOX(sptree unsafe.Pointer, query *STBox) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.sptree_nn_cursor_open_stbox((*C.struct_SPTree)(unsafe.Pointer(sptree)), query._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// MeosInitializeTimezone wraps MEOS C function meos_initialize_timezone.
func MeosInitializeTimezone(name string) (_err error) {
	_c_name := C.CString(name)
	defer C.free(unsafe.Pointer(_c_name))
	C.meos_errno_reset()
	C.meos_initialize_timezone(_c_name)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosInitializeCollation wraps MEOS C function meos_initialize_collation.
func MeosInitializeCollation() (_err error) {
	C.meos_errno_reset()
	C.meos_initialize_collation()
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosFinalizeTimezone wraps MEOS C function meos_finalize_timezone.
func MeosFinalizeTimezone() (_err error) {
	C.meos_errno_reset()
	C.meos_finalize_timezone()
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosFinalizeCollation wraps MEOS C function meos_finalize_collation.
func MeosFinalizeCollation() (_err error) {
	C.meos_errno_reset()
	C.meos_finalize_collation()
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosFinalizeProjsrs wraps MEOS C function meos_finalize_projsrs.
func MeosFinalizeProjsrs() (_err error) {
	C.meos_errno_reset()
	C.meos_finalize_projsrs()
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosFinalizeRelate wraps MEOS C function meos_finalize_relate.
func MeosFinalizeRelate() (_err error) {
	C.meos_errno_reset()
	C.meos_finalize_relate()
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosFinalizeWays wraps MEOS C function meos_finalize_ways.
func MeosFinalizeWays() (_err error) {
	C.meos_errno_reset()
	C.meos_finalize_ways()
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosSetDatestyle wraps MEOS C function meos_set_datestyle.
func MeosSetDatestyle(newval string, extra unsafe.Pointer) (_r0 bool, _err error) {
	_c_newval := C.CString(newval)
	defer C.free(unsafe.Pointer(_c_newval))
	C.meos_errno_reset()
	_cret := C.meos_set_datestyle(_c_newval, unsafe.Pointer(extra))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// MeosSetIntervalstyle wraps MEOS C function meos_set_intervalstyle.
func MeosSetIntervalstyle(newval string, extra int) (_r0 bool, _err error) {
	_c_newval := C.CString(newval)
	defer C.free(unsafe.Pointer(_c_newval))
	var _n_extra int32
	if _n_extra, _err = Int32Of(extra, "MeosSetIntervalstyle(extra)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.meos_set_intervalstyle(_c_newval, C.int(_n_extra))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// MeosGetDatestyle wraps MEOS C function meos_get_datestyle.
func MeosGetDatestyle() (_r0 string, _err error) {
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.meos_get_datestyle(&_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// MeosGetIntervalstyle wraps MEOS C function meos_get_intervalstyle.
func MeosGetIntervalstyle() (_r0 string, _err error) {
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.meos_get_intervalstyle(&_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// MeosSetSpatialRefSysCsv wraps MEOS C function meos_set_spatial_ref_sys_csv.
func MeosSetSpatialRefSysCsv(path string) (_err error) {
	_c_path := C.CString(path)
	defer C.free(unsafe.Pointer(_c_path))
	C.meos_errno_reset()
	C.meos_set_spatial_ref_sys_csv(_c_path)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosSetWaysCsv wraps MEOS C function meos_set_ways_csv.
func MeosSetWaysCsv(path string) (_err error) {
	_c_path := C.CString(path)
	defer C.free(unsafe.Pointer(_c_path))
	C.meos_errno_reset()
	C.meos_set_ways_csv(_c_path)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosInitialize wraps MEOS C function meos_initialize.
func MeosInitialize() (_err error) {
	C.meos_errno_reset()
	C.meos_initialize()
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosFinalize wraps MEOS C function meos_finalize.
func MeosFinalize() (_err error) {
	C.meos_errno_reset()
	C.meos_finalize()
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// MeosVersion wraps MEOS C function meos_version.
func MeosVersion() (_r0 string, _err error) {
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.meos_version(&_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// MeosFullVersion wraps MEOS C function meos_full_version.
func MeosFullVersion() (_r0 string, _err error) {
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.meos_full_version(&_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// BigintsetIn wraps MEOS C function bigintset_in.
func BigintsetIn(str string) (_r0 *Set, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.bigintset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// BigintspanExpand wraps MEOS C function bigintspan_expand.
func BigintspanExpand(s *Span, value int64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspan_expand(s._inner, C.int64_t(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// BigintspanIn wraps MEOS C function bigintspan_in.
func BigintspanIn(str string) (_r0 *Span, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.bigintspan_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// BigintspansetIn wraps MEOS C function bigintspanset_in.
func BigintspansetIn(str string) (_r0 *SpanSet, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.bigintspanset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// DatesetIn wraps MEOS C function dateset_in.
func DatesetIn(str string) (_r0 *Set, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.dateset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// DatespanIn wraps MEOS C function datespan_in.
func DatespanIn(str string) (_r0 *Span, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.datespan_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// DatespansetIn wraps MEOS C function datespanset_in.
func DatespansetIn(str string) (_r0 *SpanSet, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.datespanset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// FloatsetIn wraps MEOS C function floatset_in.
func FloatsetIn(str string) (_r0 *Set, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.floatset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// FloatspanExpand wraps MEOS C function floatspan_expand.
func FloatspanExpand(s *Span, value float64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspan_expand(s._inner, C.double(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// FloatspanIn wraps MEOS C function floatspan_in.
func FloatspanIn(str string) (_r0 *Span, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.floatspan_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// FloatspansetIn wraps MEOS C function floatspanset_in.
func FloatspansetIn(str string) (_r0 *SpanSet, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.floatspanset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntsetIn wraps MEOS C function intset_in.
func IntsetIn(str string) (_r0 *Set, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.intset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntspanExpand wraps MEOS C function intspan_expand.
func IntspanExpand(s *Span, value int32) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intspan_expand(s._inner, C.int32_t(value))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntspanIn wraps MEOS C function intspan_in.
func IntspanIn(str string) (_r0 *Span, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.intspan_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntspansetIn wraps MEOS C function intspanset_in.
func IntspansetIn(str string) (_r0 *SpanSet, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.intspanset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// SetAsHexwkb wraps MEOS C function set_as_hexwkb.
func SetAsHexwkb(s *Set, variant uint8) (_r0 string, _err error) {
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.set_as_hexwkb(s._inner, C.uint8_t(variant), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// SetAsWKB wraps MEOS C function set_as_wkb.
func SetAsWKB(s *Set, variant uint8, size_out unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.set_as_wkb(s._inner, C.uint8_t(variant), (*C.size_t)(unsafe.Pointer(size_out)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SetFromHexwkb wraps MEOS C function set_from_hexwkb.
func SetFromHexwkb(hexwkb string) (_r0 *Set, _err error) {
	_c_hexwkb := C.CString(hexwkb)
	defer C.free(unsafe.Pointer(_c_hexwkb))
	C.meos_errno_reset()
	_cret := C.set_from_hexwkb(_c_hexwkb)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// SetFromWKB wraps MEOS C function set_from_wkb.
func SetFromWKB(wkb unsafe.Pointer, size uint) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.set_from_wkb((*C.uint8_t)(unsafe.Pointer(wkb)), C.size_t(size))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// SetOut wraps MEOS C function set_out.
func SetOut(s *Set, maxdd int) (_r0 string, _err error) {
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "SetOut(maxdd)"); _err != nil {
		return
	}
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.set_out(s._inner, C.int(_n_maxdd), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// SpanAsHexwkb wraps MEOS C function span_as_hexwkb.
func SpanAsHexwkb(s *Span, variant uint8) (_r0 string, _err error) {
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.span_as_hexwkb(s._inner, C.uint8_t(variant), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// SpanAsWKB wraps MEOS C function span_as_wkb.
func SpanAsWKB(s *Span, variant uint8, size_out unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.span_as_wkb(s._inner, C.uint8_t(variant), (*C.size_t)(unsafe.Pointer(size_out)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SpanFromHexwkb wraps MEOS C function span_from_hexwkb.
func SpanFromHexwkb(hexwkb string) (_r0 *Span, _err error) {
	_c_hexwkb := C.CString(hexwkb)
	defer C.free(unsafe.Pointer(_c_hexwkb))
	C.meos_errno_reset()
	_cret := C.span_from_hexwkb(_c_hexwkb)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SpanFromWKB wraps MEOS C function span_from_wkb.
func SpanFromWKB(wkb unsafe.Pointer, size uint) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.span_from_wkb((*C.uint8_t)(unsafe.Pointer(wkb)), C.size_t(size))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SpanOut wraps MEOS C function span_out.
func SpanOut(s *Span, maxdd int) (_r0 string, _err error) {
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "SpanOut(maxdd)"); _err != nil {
		return
	}
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.span_out(s._inner, C.int(_n_maxdd), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// SpansetAsHexwkb wraps MEOS C function spanset_as_hexwkb.
func SpansetAsHexwkb(ss *SpanSet, variant uint8) (_r0 string, _err error) {
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.spanset_as_hexwkb(ss._inner, C.uint8_t(variant), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// SpansetAsWKB wraps MEOS C function spanset_as_wkb.
func SpansetAsWKB(ss *SpanSet, variant uint8, size_out unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_as_wkb(ss._inner, C.uint8_t(variant), (*C.size_t)(unsafe.Pointer(size_out)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SpansetFromHexwkb wraps MEOS C function spanset_from_hexwkb.
func SpansetFromHexwkb(hexwkb string) (_r0 *SpanSet, _err error) {
	_c_hexwkb := C.CString(hexwkb)
	defer C.free(unsafe.Pointer(_c_hexwkb))
	C.meos_errno_reset()
	_cret := C.spanset_from_hexwkb(_c_hexwkb)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// SpansetFromWKB wraps MEOS C function spanset_from_wkb.
func SpansetFromWKB(wkb unsafe.Pointer, size uint) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_from_wkb((*C.uint8_t)(unsafe.Pointer(wkb)), C.size_t(size))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// SpansetOut wraps MEOS C function spanset_out.
func SpansetOut(ss *SpanSet, maxdd int) (_r0 string, _err error) {
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "SpansetOut(maxdd)"); _err != nil {
		return
	}
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.spanset_out(ss._inner, C.int(_n_maxdd), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// TextsetIn wraps MEOS C function textset_in.
func TextsetIn(str string) (_r0 *Set, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.textset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TstzsetIn wraps MEOS C function tstzset_in.
func TstzsetIn(str string) (_r0 *Set, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tstzset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TstzspanIn wraps MEOS C function tstzspan_in.
func TstzspanIn(str string) (_r0 *Span, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tstzspan_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TstzspansetIn wraps MEOS C function tstzspanset_in.
func TstzspansetIn(str string) (_r0 *SpanSet, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tstzspanset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// BigintsetMake wraps MEOS C function bigintset_make.
func BigintsetMake(values unsafe.Pointer, count int) (_r0 *Set, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "BigintsetMake(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.bigintset_make((*C.int64_t)(unsafe.Pointer(values)), C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// BigintspanMake wraps MEOS C function bigintspan_make.
func BigintspanMake(lower int64, upper int64, lower_inc bool, upper_inc bool) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspan_make(C.int64_t(lower), C.int64_t(upper), C.bool(lower_inc), C.bool(upper_inc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// DatesetMake wraps MEOS C function dateset_make.
func DatesetMake(values unsafe.Pointer, count int) (_r0 *Set, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "DatesetMake(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.dateset_make((*C.DateADT)(unsafe.Pointer(values)), C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// DatespanMake wraps MEOS C function datespan_make.
func DatespanMake(lower int32, upper int32, lower_inc bool, upper_inc bool) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.datespan_make(C.DateADT(lower), C.DateADT(upper), C.bool(lower_inc), C.bool(upper_inc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// FloatsetMake wraps MEOS C function floatset_make.
func FloatsetMake(values unsafe.Pointer, count int) (_r0 *Set, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "FloatsetMake(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.floatset_make((*C.double)(unsafe.Pointer(values)), C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// FloatspanMake wraps MEOS C function floatspan_make.
func FloatspanMake(lower float64, upper float64, lower_inc bool, upper_inc bool) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspan_make(C.double(lower), C.double(upper), C.bool(lower_inc), C.bool(upper_inc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntsetMake wraps MEOS C function intset_make.
func IntsetMake(values unsafe.Pointer, count int) (_r0 *Set, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "IntsetMake(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.intset_make((*C.int32_t)(unsafe.Pointer(values)), C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntspanMake wraps MEOS C function intspan_make.
func IntspanMake(lower int32, upper int32, lower_inc bool, upper_inc bool) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intspan_make(C.int32_t(lower), C.int32_t(upper), C.bool(lower_inc), C.bool(upper_inc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SetCopy wraps MEOS C function set_copy.
func SetCopy(s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.set_copy(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// SpanCopy wraps MEOS C function span_copy.
func SpanCopy(s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.span_copy(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SpansetCopy wraps MEOS C function spanset_copy.
func SpansetCopy(ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_copy(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// SpansetMake wraps MEOS C function spanset_make.
func SpansetMake(spans *Span, count int) (_r0 *SpanSet, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "SpansetMake(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.spanset_make(spans._inner, C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// TextsetMake wraps MEOS C function textset_make.
func TextsetMake(values unsafe.Pointer, count int) (_r0 *Set, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TextsetMake(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.textset_make((**C.text)(unsafe.Pointer(values)), C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TstzsetMake wraps MEOS C function tstzset_make.
func TstzsetMake(values unsafe.Pointer, count int) (_r0 *Set, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TstzsetMake(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tstzset_make((*C.TimestampTz)(unsafe.Pointer(values)), C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TstzspanMake wraps MEOS C function tstzspan_make.
func TstzspanMake(lower int64, upper int64, lower_inc bool, upper_inc bool) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspan_make(C.TimestampTz(lower), C.TimestampTz(upper), C.bool(lower_inc), C.bool(upper_inc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// BigintToSet wraps MEOS C function bigint_to_set.
func BigintToSet(i int64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.bigint_to_set(C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// BigintToSpan wraps MEOS C function bigint_to_span.
func BigintToSpan(i int64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.bigint_to_span(C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// BigintToSpanset wraps MEOS C function bigint_to_spanset.
func BigintToSpanset(i int64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.bigint_to_spanset(C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// DateToSet wraps MEOS C function date_to_set.
func DateToSet(d int32) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.date_to_set(C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// DateToSpan wraps MEOS C function date_to_span.
func DateToSpan(d int32) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.date_to_span(C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// DateToSpanset wraps MEOS C function date_to_spanset.
func DateToSpanset(d int32) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.date_to_spanset(C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// DateToUnixDays wraps MEOS C function date_to_unix_days.
func DateToUnixDays(d int32) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.date_to_unix_days(C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DatesetOrigins wraps MEOS C function dateset_origins.
func DatesetOrigins(s *Set, zone string) (_r0 *Set, _err error) {
	_c_zone := cText(zone)
	defer C.free(unsafe.Pointer(_c_zone))
	C.meos_errno_reset()
	_cret := C.dateset_origins(s._inner, _c_zone)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// DatesetOriginsInterval wraps MEOS C function dateset_origins_interval.
func DatesetOriginsInterval(s *Set, zone string, local *Interval) (_r0 *Set, _err error) {
	_c_zone := cText(zone)
	defer C.free(unsafe.Pointer(_c_zone))
	C.meos_errno_reset()
	_cret := C.dateset_origins_interval(s._inner, _c_zone, local._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// DatesetToTstzset wraps MEOS C function dateset_to_tstzset.
func DatesetToTstzset(s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.dateset_to_tstzset(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// DatespanToTstzspan wraps MEOS C function datespan_to_tstzspan.
func DatespanToTstzspan(s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.datespan_to_tstzspan(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// DatespanWeekdays wraps MEOS C function datespan_weekdays.
func DatespanWeekdays(s *Span, weekdays int) (_r0 *Set, _err error) {
	var _n_weekdays int32
	if _n_weekdays, _err = Int32Of(weekdays, "DatespanWeekdays(weekdays)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.datespan_weekdays(s._inner, C.int(_n_weekdays))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// DatespansetToTstzspanset wraps MEOS C function datespanset_to_tstzspanset.
func DatespansetToTstzspanset(ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.datespanset_to_tstzspanset(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// FloatToSet wraps MEOS C function float_to_set.
func FloatToSet(d float64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.float_to_set(C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// FloatToSpan wraps MEOS C function float_to_span.
func FloatToSpan(d float64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.float_to_span(C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// FloatToSpanset wraps MEOS C function float_to_spanset.
func FloatToSpanset(d float64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.float_to_spanset(C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// FloatsetToIntset wraps MEOS C function floatset_to_intset.
func FloatsetToIntset(s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.floatset_to_intset(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// FloatspanToIntspan wraps MEOS C function floatspan_to_intspan.
func FloatspanToIntspan(s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspan_to_intspan(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// FloatspanToBigintspan wraps MEOS C function floatspan_to_bigintspan.
func FloatspanToBigintspan(s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspan_to_bigintspan(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// FloatspansetToIntspanset wraps MEOS C function floatspanset_to_intspanset.
func FloatspansetToIntspanset(ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspanset_to_intspanset(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntToSet wraps MEOS C function int_to_set.
func IntToSet(i int32) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.int_to_set(C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntToSpan wraps MEOS C function int_to_span.
func IntToSpan(i int32) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.int_to_span(C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntToSpanset wraps MEOS C function int_to_spanset.
func IntToSpanset(i int32) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.int_to_spanset(C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntsetToFloatset wraps MEOS C function intset_to_floatset.
func IntsetToFloatset(s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.intset_to_floatset(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntspanToFloatspan wraps MEOS C function intspan_to_floatspan.
func IntspanToFloatspan(s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intspan_to_floatspan(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntspanToBigintspan wraps MEOS C function intspan_to_bigintspan.
func IntspanToBigintspan(s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intspan_to_bigintspan(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// BigintspanToIntspan wraps MEOS C function bigintspan_to_intspan.
func BigintspanToIntspan(s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspan_to_intspan(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// BigintspanToFloatspan wraps MEOS C function bigintspan_to_floatspan.
func BigintspanToFloatspan(s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspan_to_floatspan(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntspansetToFloatspanset wraps MEOS C function intspanset_to_floatspanset.
func IntspansetToFloatspanset(ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intspanset_to_floatspanset(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntervalFromParts wraps MEOS C function interval_from_parts.
func IntervalFromParts(months int32, days int32, us int64) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.interval_from_parts(C.int32_t(months), C.int32_t(days), C.int64_t(us))
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// IntervalToParts wraps MEOS C function interval_to_parts.
func IntervalToParts(interv *Interval) (_r0 bool, _r1 int32, _r2 int32, _r3 int64, _err error) {
	var _out_months C.int32_t
	var _out_days C.int32_t
	var _out_us C.int64_t
	C.meos_errno_reset()
	_cret := C.interval_to_parts(interv._inner, &_out_months, &_out_days, &_out_us)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int32(_out_months), int32(_out_days), int64(_out_us), nil
}

// SetToSpan wraps MEOS C function set_to_span.
func SetToSpan(s *Set) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.set_to_span(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SetToSpanset wraps MEOS C function set_to_spanset.
func SetToSpanset(s *Set) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.set_to_spanset(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// SpanToSpanset wraps MEOS C function span_to_spanset.
func SpanToSpanset(s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.span_to_spanset(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// TextToSet wraps MEOS C function text_to_set.
func TextToSet(txt string) (_r0 *Set, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.text_to_set(_c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TimestampToUnixUs wraps MEOS C function timestamp_to_unix_us.
func TimestampToUnixUs(ts int64) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.timestamp_to_unix_us(C.Timestamp(ts))
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TimestamptzToSet wraps MEOS C function timestamptz_to_set.
func TimestamptzToSet(t int64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.timestamptz_to_set(C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TimestamptzToSpan wraps MEOS C function timestamptz_to_span.
func TimestamptzToSpan(t int64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.timestamptz_to_span(C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TimestamptzToSpanset wraps MEOS C function timestamptz_to_spanset.
func TimestamptzToSpanset(t int64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.timestamptz_to_spanset(C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// TimestamptzToUnixMs wraps MEOS C function timestamptz_to_unix_ms.
func TimestamptzToUnixMs(t int64) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.timestamptz_to_unix_ms(C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TimestamptzToUnixUs wraps MEOS C function timestamptz_to_unix_us.
func TimestamptzToUnixUs(t int64) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.timestamptz_to_unix_us(C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TstzsetToDateset wraps MEOS C function tstzset_to_dateset.
func TstzsetToDateset(s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzset_to_dateset(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TstzspanToDatespan wraps MEOS C function tstzspan_to_datespan.
func TstzspanToDatespan(s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspan_to_datespan(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TstzspansetToDatespanset wraps MEOS C function tstzspanset_to_datespanset.
func TstzspansetToDatespanset(ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspanset_to_datespanset(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnixDaysToDate wraps MEOS C function unix_days_to_date.
func UnixDaysToDate(days int32) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.unix_days_to_date(C.int32_t(days))
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// UnixMsToTimestamptz wraps MEOS C function unix_ms_to_timestamptz.
func UnixMsToTimestamptz(ms int64) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.unix_ms_to_timestamptz(C.int64_t(ms))
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// UnixUsToTimestamp wraps MEOS C function unix_us_to_timestamp.
func UnixUsToTimestamp(us int64) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.unix_us_to_timestamp(C.int64_t(us))
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// UnixUsToTimestamptz wraps MEOS C function unix_us_to_timestamptz.
func UnixUsToTimestamptz(us int64) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.unix_us_to_timestamptz(C.int64_t(us))
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// BigintsetEndValue wraps MEOS C function bigintset_end_value.
func BigintsetEndValue(s *Set) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintset_end_value(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// BigintsetStartValue wraps MEOS C function bigintset_start_value.
func BigintsetStartValue(s *Set) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintset_start_value(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// BigintsetValueN wraps MEOS C function bigintset_value_n.
func BigintsetValueN(s *Set, n int) (_r0 bool, _r1 int64, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "BigintsetValueN(n)"); _err != nil {
		return
	}
	var _out_result C.int64_t
	C.meos_errno_reset()
	_cret := C.bigintset_value_n(s._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int64(_out_result), nil
}

// BigintsetValues wraps MEOS C function bigintset_values.
func BigintsetValues(s *Set, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintset_values(s._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// BigintspanLower wraps MEOS C function bigintspan_lower.
func BigintspanLower(s *Span) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspan_lower(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// BigintspanUpper wraps MEOS C function bigintspan_upper.
func BigintspanUpper(s *Span) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspan_upper(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// BigintspanWidth wraps MEOS C function bigintspan_width.
func BigintspanWidth(s *Span) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspan_width(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// BigintspansetLower wraps MEOS C function bigintspanset_lower.
func BigintspansetLower(ss *SpanSet) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspanset_lower(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// BigintspansetUpper wraps MEOS C function bigintspanset_upper.
func BigintspansetUpper(ss *SpanSet) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspanset_upper(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// BigintspansetWidth wraps MEOS C function bigintspanset_width.
func BigintspansetWidth(ss *SpanSet, boundspan bool) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspanset_width(ss._inner, C.bool(boundspan))
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// DatesetEndValue wraps MEOS C function dateset_end_value.
func DatesetEndValue(s *Set) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.dateset_end_value(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DatesetStartValue wraps MEOS C function dateset_start_value.
func DatesetStartValue(s *Set) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.dateset_start_value(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DatesetValueN wraps MEOS C function dateset_value_n.
func DatesetValueN(s *Set, n int) (_r0 bool, _r1 int32, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "DatesetValueN(n)"); _err != nil {
		return
	}
	var _out_result C.DateADT
	C.meos_errno_reset()
	_cret := C.dateset_value_n(s._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int32(_out_result), nil
}

// DatesetValues wraps MEOS C function dateset_values.
func DatesetValues(s *Set, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.dateset_values(s._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// DatespanDuration wraps MEOS C function datespan_duration.
func DatespanDuration(s *Span) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.datespan_duration(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// DatespanLower wraps MEOS C function datespan_lower.
func DatespanLower(s *Span) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.datespan_lower(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DatespanUpper wraps MEOS C function datespan_upper.
func DatespanUpper(s *Span) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.datespan_upper(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DatespansetDateN wraps MEOS C function datespanset_date_n.
func DatespansetDateN(ss *SpanSet, n int) (_r0 bool, _r1 int32, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "DatespansetDateN(n)"); _err != nil {
		return
	}
	var _out_result C.DateADT
	C.meos_errno_reset()
	_cret := C.datespanset_date_n(ss._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int32(_out_result), nil
}

// DatespansetDates wraps MEOS C function datespanset_dates.
func DatespansetDates(ss *SpanSet) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.datespanset_dates(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// DatespansetDuration wraps MEOS C function datespanset_duration.
func DatespansetDuration(ss *SpanSet, boundspan bool) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.datespanset_duration(ss._inner, C.bool(boundspan))
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// DatespansetEndDate wraps MEOS C function datespanset_end_date.
func DatespansetEndDate(ss *SpanSet) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.datespanset_end_date(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DatespansetLower wraps MEOS C function datespanset_lower.
func DatespansetLower(ss *SpanSet) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.datespanset_lower(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DatespansetNumDates wraps MEOS C function datespanset_num_dates.
func DatespansetNumDates(ss *SpanSet) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.datespanset_num_dates(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// DatespansetStartDate wraps MEOS C function datespanset_start_date.
func DatespansetStartDate(ss *SpanSet) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.datespanset_start_date(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DatespansetUpper wraps MEOS C function datespanset_upper.
func DatespansetUpper(ss *SpanSet) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.datespanset_upper(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// FloatsetEndValue wraps MEOS C function floatset_end_value.
func FloatsetEndValue(s *Set) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.floatset_end_value(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// FloatsetStartValue wraps MEOS C function floatset_start_value.
func FloatsetStartValue(s *Set) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.floatset_start_value(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// FloatsetValueN wraps MEOS C function floatset_value_n.
func FloatsetValueN(s *Set, n int) (_r0 bool, _r1 float64, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "FloatsetValueN(n)"); _err != nil {
		return
	}
	var _out_result C.double
	C.meos_errno_reset()
	_cret := C.floatset_value_n(s._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), float64(_out_result), nil
}

// FloatsetValues wraps MEOS C function floatset_values.
func FloatsetValues(s *Set, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.floatset_values(s._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// FloatspanLower wraps MEOS C function floatspan_lower.
func FloatspanLower(s *Span) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspan_lower(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// FloatspanUpper wraps MEOS C function floatspan_upper.
func FloatspanUpper(s *Span) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspan_upper(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// FloatspanWidth wraps MEOS C function floatspan_width.
func FloatspanWidth(s *Span) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspan_width(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// FloatspansetLower wraps MEOS C function floatspanset_lower.
func FloatspansetLower(ss *SpanSet) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspanset_lower(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// FloatspansetUpper wraps MEOS C function floatspanset_upper.
func FloatspansetUpper(ss *SpanSet) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspanset_upper(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// FloatspansetWidth wraps MEOS C function floatspanset_width.
func FloatspansetWidth(ss *SpanSet, boundspan bool) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspanset_width(ss._inner, C.bool(boundspan))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// IntsetEndValue wraps MEOS C function intset_end_value.
func IntsetEndValue(s *Set) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.intset_end_value(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// IntsetStartValue wraps MEOS C function intset_start_value.
func IntsetStartValue(s *Set) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.intset_start_value(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// IntsetValueN wraps MEOS C function intset_value_n.
func IntsetValueN(s *Set, n int) (_r0 bool, _r1 int32, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "IntsetValueN(n)"); _err != nil {
		return
	}
	var _out_result C.int32_t
	C.meos_errno_reset()
	_cret := C.intset_value_n(s._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int32(_out_result), nil
}

// IntsetValues wraps MEOS C function intset_values.
func IntsetValues(s *Set, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.intset_values(s._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// IntspanLower wraps MEOS C function intspan_lower.
func IntspanLower(s *Span) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.intspan_lower(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// IntspanUpper wraps MEOS C function intspan_upper.
func IntspanUpper(s *Span) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.intspan_upper(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// IntspanWidth wraps MEOS C function intspan_width.
func IntspanWidth(s *Span) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.intspan_width(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// IntspansetLower wraps MEOS C function intspanset_lower.
func IntspansetLower(ss *SpanSet) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.intspanset_lower(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// IntspansetUpper wraps MEOS C function intspanset_upper.
func IntspansetUpper(ss *SpanSet) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.intspanset_upper(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// IntspansetWidth wraps MEOS C function intspanset_width.
func IntspansetWidth(ss *SpanSet, boundspan bool) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.intspanset_width(ss._inner, C.bool(boundspan))
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// SetHash wraps MEOS C function set_hash.
func SetHash(s *Set) (_r0 uint32, _err error) {
	C.meos_errno_reset()
	_cret := C.set_hash(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uint32(_cret), nil
}

// SetHashExtended wraps MEOS C function set_hash_extended.
func SetHashExtended(s *Set, seed uint64) (_r0 uint64, _err error) {
	C.meos_errno_reset()
	_cret := C.set_hash_extended(s._inner, C.uint64_t(seed))
	if _err = meosError(); _err != nil {
		return
	}
	return uint64(_cret), nil
}

// SetMemSize wraps MEOS C function set_mem_size.
func SetMemSize(s *Set) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.set_mem_size(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// SetNumValues wraps MEOS C function set_num_values.
func SetNumValues(s *Set) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.set_num_values(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// SpanHash wraps MEOS C function span_hash.
func SpanHash(s *Span) (_r0 uint32, _err error) {
	C.meos_errno_reset()
	_cret := C.span_hash(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uint32(_cret), nil
}

// SpanHashExtended wraps MEOS C function span_hash_extended.
func SpanHashExtended(s *Span, seed uint64) (_r0 uint64, _err error) {
	C.meos_errno_reset()
	_cret := C.span_hash_extended(s._inner, C.uint64_t(seed))
	if _err = meosError(); _err != nil {
		return
	}
	return uint64(_cret), nil
}

// SpanLowerInc wraps MEOS C function span_lower_inc.
func SpanLowerInc(s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_lower_inc(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpanUpperInc wraps MEOS C function span_upper_inc.
func SpanUpperInc(s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_upper_inc(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpansetEndSpan wraps MEOS C function spanset_end_span.
func SpansetEndSpan(ss *SpanSet) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_end_span(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SpansetHash wraps MEOS C function spanset_hash.
func SpansetHash(ss *SpanSet) (_r0 uint32, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_hash(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uint32(_cret), nil
}

// SpansetHashExtended wraps MEOS C function spanset_hash_extended.
func SpansetHashExtended(ss *SpanSet, seed uint64) (_r0 uint64, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_hash_extended(ss._inner, C.uint64_t(seed))
	if _err = meosError(); _err != nil {
		return
	}
	return uint64(_cret), nil
}

// SpansetLowerInc wraps MEOS C function spanset_lower_inc.
func SpansetLowerInc(ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_lower_inc(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpansetMemSize wraps MEOS C function spanset_mem_size.
func SpansetMemSize(ss *SpanSet) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_mem_size(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// SpansetNumSpans wraps MEOS C function spanset_num_spans.
func SpansetNumSpans(ss *SpanSet) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_num_spans(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// SpansetSpan wraps MEOS C function spanset_span.
func SpansetSpan(ss *SpanSet) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_span(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SpansetSpanN wraps MEOS C function spanset_span_n.
func SpansetSpanN(ss *SpanSet, i int) (_r0 *Span, _err error) {
	var _n_i int32
	if _n_i, _err = Int32Of(i, "SpansetSpanN(i)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.spanset_span_n(ss._inner, C.int(_n_i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SpansetSpanarr wraps MEOS C function spanset_spanarr.
func SpansetSpanarr(ss *SpanSet, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_spanarr(ss._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SpansetStartSpan wraps MEOS C function spanset_start_span.
func SpansetStartSpan(ss *SpanSet) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_start_span(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SpansetUpperInc wraps MEOS C function spanset_upper_inc.
func SpansetUpperInc(ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_upper_inc(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TextsetEndValue wraps MEOS C function textset_end_value.
func TextsetEndValue(s *Set) (_r0 string, _err error) {
	C.meos_errno_reset()
	_cret := C.textset_end_value(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return goText(_cret), nil
}

// TextsetStartValue wraps MEOS C function textset_start_value.
func TextsetStartValue(s *Set) (_r0 string, _err error) {
	C.meos_errno_reset()
	_cret := C.textset_start_value(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return goText(_cret), nil
}

// TextsetValueN wraps MEOS C function textset_value_n.
func TextsetValueN(s *Set, n int) (_r0 bool, _r1 string, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "TextsetValueN(n)"); _err != nil {
		return
	}
	var _out_result *C.text
	C.meos_errno_reset()
	_cret := C.textset_value_n(s._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), goText(_out_result), nil
}

// TextsetValues wraps MEOS C function textset_values.
func TextsetValues(s *Set, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.textset_values(s._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TstzsetEndValue wraps MEOS C function tstzset_end_value.
func TstzsetEndValue(s *Set) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzset_end_value(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TstzsetStartValue wraps MEOS C function tstzset_start_value.
func TstzsetStartValue(s *Set) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzset_start_value(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TstzsetValueN wraps MEOS C function tstzset_value_n.
func TstzsetValueN(s *Set, n int) (_r0 bool, _r1 int64, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "TstzsetValueN(n)"); _err != nil {
		return
	}
	var _out_result C.TimestampTz
	C.meos_errno_reset()
	_cret := C.tstzset_value_n(s._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int64(_out_result), nil
}

// TstzsetValues wraps MEOS C function tstzset_values.
func TstzsetValues(s *Set, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzset_values(s._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TstzspanDuration wraps MEOS C function tstzspan_duration.
func TstzspanDuration(s *Span) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspan_duration(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// TstzspanLower wraps MEOS C function tstzspan_lower.
func TstzspanLower(s *Span) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspan_lower(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TstzspanUpper wraps MEOS C function tstzspan_upper.
func TstzspanUpper(s *Span) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspan_upper(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TstzspansetDuration wraps MEOS C function tstzspanset_duration.
func TstzspansetDuration(ss *SpanSet, boundspan bool) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspanset_duration(ss._inner, C.bool(boundspan))
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// TstzspansetEndTimestamptz wraps MEOS C function tstzspanset_end_timestamptz.
func TstzspansetEndTimestamptz(ss *SpanSet) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspanset_end_timestamptz(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TstzspansetLower wraps MEOS C function tstzspanset_lower.
func TstzspansetLower(ss *SpanSet) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspanset_lower(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TstzspansetNumTimestamps wraps MEOS C function tstzspanset_num_timestamps.
func TstzspansetNumTimestamps(ss *SpanSet) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspanset_num_timestamps(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// TstzspansetStartTimestamptz wraps MEOS C function tstzspanset_start_timestamptz.
func TstzspansetStartTimestamptz(ss *SpanSet) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspanset_start_timestamptz(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TstzspansetTimestamps wraps MEOS C function tstzspanset_timestamps.
func TstzspansetTimestamps(ss *SpanSet) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspanset_timestamps(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TstzspansetTimestamptzN wraps MEOS C function tstzspanset_timestamptz_n.
func TstzspansetTimestamptzN(ss *SpanSet, n int) (_r0 bool, _r1 int64, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "TstzspansetTimestamptzN(n)"); _err != nil {
		return
	}
	var _out_result C.TimestampTz
	C.meos_errno_reset()
	_cret := C.tstzspanset_timestamptz_n(ss._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int64(_out_result), nil
}

// TstzspansetUpper wraps MEOS C function tstzspanset_upper.
func TstzspansetUpper(ss *SpanSet) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspanset_upper(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// BigintsetScale wraps MEOS C function bigintset_scale.
func BigintsetScale(s *Set, width int64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintset_scale(s._inner, C.int64_t(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// BigintsetShiftScale wraps MEOS C function bigintset_shift_scale.
func BigintsetShiftScale(s *Set, shift int64, width int64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintset_shift_scale(s._inner, C.int64_t(shift), C.int64_t(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// BigintsetShift wraps MEOS C function bigintset_shift.
func BigintsetShift(s *Set, shift int64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintset_shift(s._inner, C.int64_t(shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// BigintspanScale wraps MEOS C function bigintspan_scale.
func BigintspanScale(s *Span, width int64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspan_scale(s._inner, C.int64_t(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// BigintspanShiftScale wraps MEOS C function bigintspan_shift_scale.
func BigintspanShiftScale(s *Span, shift int64, width int64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspan_shift_scale(s._inner, C.int64_t(shift), C.int64_t(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// BigintspanShift wraps MEOS C function bigintspan_shift.
func BigintspanShift(s *Span, shift int64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspan_shift(s._inner, C.int64_t(shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// BigintspansetScale wraps MEOS C function bigintspanset_scale.
func BigintspansetScale(ss *SpanSet, width int64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspanset_scale(ss._inner, C.int64_t(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// BigintspansetShiftScale wraps MEOS C function bigintspanset_shift_scale.
func BigintspansetShiftScale(ss *SpanSet, shift int64, width int64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspanset_shift_scale(ss._inner, C.int64_t(shift), C.int64_t(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// BigintspansetShift wraps MEOS C function bigintspanset_shift.
func BigintspansetShift(ss *SpanSet, shift int64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspanset_shift(ss._inner, C.int64_t(shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// DatesetScale wraps MEOS C function dateset_scale.
func DatesetScale(s *Set, width int) (_r0 *Set, _err error) {
	var _n_width int32
	if _n_width, _err = Int32Of(width, "DatesetScale(width)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.dateset_scale(s._inner, C.int(_n_width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// DatesetShiftScale wraps MEOS C function dateset_shift_scale.
func DatesetShiftScale(s *Set, shift int, width int) (_r0 *Set, _err error) {
	var _n_shift int32
	if _n_shift, _err = Int32Of(shift, "DatesetShiftScale(shift)"); _err != nil {
		return
	}
	var _n_width int32
	if _n_width, _err = Int32Of(width, "DatesetShiftScale(width)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.dateset_shift_scale(s._inner, C.int(_n_shift), C.int(_n_width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// DatesetShift wraps MEOS C function dateset_shift.
func DatesetShift(s *Set, shift int) (_r0 *Set, _err error) {
	var _n_shift int32
	if _n_shift, _err = Int32Of(shift, "DatesetShift(shift)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.dateset_shift(s._inner, C.int(_n_shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// DatespanScale wraps MEOS C function datespan_scale.
func DatespanScale(s *Span, width int) (_r0 *Span, _err error) {
	var _n_width int32
	if _n_width, _err = Int32Of(width, "DatespanScale(width)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.datespan_scale(s._inner, C.int(_n_width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// DatespanShiftScale wraps MEOS C function datespan_shift_scale.
func DatespanShiftScale(s *Span, shift int, width int) (_r0 *Span, _err error) {
	var _n_shift int32
	if _n_shift, _err = Int32Of(shift, "DatespanShiftScale(shift)"); _err != nil {
		return
	}
	var _n_width int32
	if _n_width, _err = Int32Of(width, "DatespanShiftScale(width)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.datespan_shift_scale(s._inner, C.int(_n_shift), C.int(_n_width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// DatespanShift wraps MEOS C function datespan_shift.
func DatespanShift(s *Span, shift int) (_r0 *Span, _err error) {
	var _n_shift int32
	if _n_shift, _err = Int32Of(shift, "DatespanShift(shift)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.datespan_shift(s._inner, C.int(_n_shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// DatespansetScale wraps MEOS C function datespanset_scale.
func DatespansetScale(ss *SpanSet, width int) (_r0 *SpanSet, _err error) {
	var _n_width int32
	if _n_width, _err = Int32Of(width, "DatespansetScale(width)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.datespanset_scale(ss._inner, C.int(_n_width))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// DatespansetShiftScale wraps MEOS C function datespanset_shift_scale.
func DatespansetShiftScale(ss *SpanSet, shift int, width int) (_r0 *SpanSet, _err error) {
	var _n_shift int32
	if _n_shift, _err = Int32Of(shift, "DatespansetShiftScale(shift)"); _err != nil {
		return
	}
	var _n_width int32
	if _n_width, _err = Int32Of(width, "DatespansetShiftScale(width)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.datespanset_shift_scale(ss._inner, C.int(_n_shift), C.int(_n_width))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// DatespansetShift wraps MEOS C function datespanset_shift.
func DatespansetShift(ss *SpanSet, shift int) (_r0 *SpanSet, _err error) {
	var _n_shift int32
	if _n_shift, _err = Int32Of(shift, "DatespansetShift(shift)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.datespanset_shift(ss._inner, C.int(_n_shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// FloatsetCeil wraps MEOS C function floatset_ceil.
func FloatsetCeil(s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.floatset_ceil(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// FloatsetDegrees wraps MEOS C function floatset_degrees.
func FloatsetDegrees(s *Set, normalize bool) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.floatset_degrees(s._inner, C.bool(normalize))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// FloatsetFloor wraps MEOS C function floatset_floor.
func FloatsetFloor(s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.floatset_floor(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// FloatsetRadians wraps MEOS C function floatset_radians.
func FloatsetRadians(s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.floatset_radians(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// FloatsetScale wraps MEOS C function floatset_scale.
func FloatsetScale(s *Set, width float64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.floatset_scale(s._inner, C.double(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// FloatsetShiftScale wraps MEOS C function floatset_shift_scale.
func FloatsetShiftScale(s *Set, shift float64, width float64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.floatset_shift_scale(s._inner, C.double(shift), C.double(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// FloatsetShift wraps MEOS C function floatset_shift.
func FloatsetShift(s *Set, shift float64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.floatset_shift(s._inner, C.double(shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// FloatspanCeil wraps MEOS C function floatspan_ceil.
func FloatspanCeil(s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspan_ceil(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// FloatspanDegrees wraps MEOS C function floatspan_degrees.
func FloatspanDegrees(s *Span, normalize bool) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspan_degrees(s._inner, C.bool(normalize))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// FloatspanFloor wraps MEOS C function floatspan_floor.
func FloatspanFloor(s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspan_floor(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// FloatspanRadians wraps MEOS C function floatspan_radians.
func FloatspanRadians(s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspan_radians(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// FloatspanRound wraps MEOS C function floatspan_round.
func FloatspanRound(s *Span, maxdd int) (_r0 *Span, _err error) {
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "FloatspanRound(maxdd)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.floatspan_round(s._inner, C.int(_n_maxdd))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// FloatspanScale wraps MEOS C function floatspan_scale.
func FloatspanScale(s *Span, width float64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspan_scale(s._inner, C.double(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// FloatspanShiftScale wraps MEOS C function floatspan_shift_scale.
func FloatspanShiftScale(s *Span, shift float64, width float64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspan_shift_scale(s._inner, C.double(shift), C.double(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// FloatspanShift wraps MEOS C function floatspan_shift.
func FloatspanShift(s *Span, shift float64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspan_shift(s._inner, C.double(shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// FloatspansetCeil wraps MEOS C function floatspanset_ceil.
func FloatspansetCeil(ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspanset_ceil(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// FloatspansetFloor wraps MEOS C function floatspanset_floor.
func FloatspansetFloor(ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspanset_floor(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// FloatspansetDegrees wraps MEOS C function floatspanset_degrees.
func FloatspansetDegrees(ss *SpanSet, normalize bool) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspanset_degrees(ss._inner, C.bool(normalize))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// FloatspansetRadians wraps MEOS C function floatspanset_radians.
func FloatspansetRadians(ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspanset_radians(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// FloatspansetRound wraps MEOS C function floatspanset_round.
func FloatspansetRound(ss *SpanSet, maxdd int) (_r0 *SpanSet, _err error) {
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "FloatspansetRound(maxdd)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.floatspanset_round(ss._inner, C.int(_n_maxdd))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// FloatspansetScale wraps MEOS C function floatspanset_scale.
func FloatspansetScale(ss *SpanSet, width float64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspanset_scale(ss._inner, C.double(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// FloatspansetShiftScale wraps MEOS C function floatspanset_shift_scale.
func FloatspansetShiftScale(ss *SpanSet, shift float64, width float64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspanset_shift_scale(ss._inner, C.double(shift), C.double(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// FloatspansetShift wraps MEOS C function floatspanset_shift.
func FloatspansetShift(ss *SpanSet, shift float64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspanset_shift(ss._inner, C.double(shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntsetScale wraps MEOS C function intset_scale.
func IntsetScale(s *Set, width int32) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.intset_scale(s._inner, C.int32_t(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntsetShiftScale wraps MEOS C function intset_shift_scale.
func IntsetShiftScale(s *Set, shift int32, width int32) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.intset_shift_scale(s._inner, C.int32_t(shift), C.int32_t(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntsetShift wraps MEOS C function intset_shift.
func IntsetShift(s *Set, shift int32) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.intset_shift(s._inner, C.int32_t(shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntspanScale wraps MEOS C function intspan_scale.
func IntspanScale(s *Span, width int32) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intspan_scale(s._inner, C.int32_t(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntspanShiftScale wraps MEOS C function intspan_shift_scale.
func IntspanShiftScale(s *Span, shift int32, width int32) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intspan_shift_scale(s._inner, C.int32_t(shift), C.int32_t(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntspanShift wraps MEOS C function intspan_shift.
func IntspanShift(s *Span, shift int32) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intspan_shift(s._inner, C.int32_t(shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntspansetScale wraps MEOS C function intspanset_scale.
func IntspansetScale(ss *SpanSet, width int32) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intspanset_scale(ss._inner, C.int32_t(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntspansetShiftScale wraps MEOS C function intspanset_shift_scale.
func IntspansetShiftScale(ss *SpanSet, shift int32, width int32) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intspanset_shift_scale(ss._inner, C.int32_t(shift), C.int32_t(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntspansetShift wraps MEOS C function intspanset_shift.
func IntspansetShift(ss *SpanSet, shift int32) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intspanset_shift(ss._inner, C.int32_t(shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// TstzspanExpand wraps MEOS C function tstzspan_expand.
func TstzspanExpand(s *Span, interv *Interval) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspan_expand(s._inner, interv._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SetRound wraps MEOS C function set_round.
func SetRound(s *Set, maxdd int) (_r0 *Set, _err error) {
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "SetRound(maxdd)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.set_round(s._inner, C.int(_n_maxdd))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TextcatTextTextset wraps MEOS C function textcat_text_textset.
func TextcatTextTextset(txt string, s *Set) (_r0 *Set, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.textcat_text_textset(_c_txt, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TextcatTextsetText wraps MEOS C function textcat_textset_text.
func TextcatTextsetText(s *Set, txt string) (_r0 *Set, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.textcat_textset_text(s._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TextsetInitcap wraps MEOS C function textset_initcap.
func TextsetInitcap(s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.textset_initcap(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TextsetLower wraps MEOS C function textset_lower.
func TextsetLower(s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.textset_lower(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TextsetUpper wraps MEOS C function textset_upper.
func TextsetUpper(s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.textset_upper(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TimestamptzTprecision wraps MEOS C function timestamptz_tprecision.
func TimestamptzTprecision(t int64, duration *Interval, torigin int64) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.timestamptz_tprecision(C.TimestampTz(t), duration._inner, C.TimestampTz(torigin))
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TstzsetScale wraps MEOS C function tstzset_scale.
func TstzsetScale(s *Set, duration *Interval) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzset_scale(s._inner, duration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TstzsetShift wraps MEOS C function tstzset_shift.
func TstzsetShift(s *Set, shift *Interval) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzset_shift(s._inner, shift._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TstzsetShiftScale wraps MEOS C function tstzset_shift_scale.
func TstzsetShiftScale(s *Set, shift *Interval, duration *Interval) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzset_shift_scale(s._inner, shift._inner, duration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TstzsetTprecision wraps MEOS C function tstzset_tprecision.
func TstzsetTprecision(s *Set, duration *Interval, torigin int64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzset_tprecision(s._inner, duration._inner, C.TimestampTz(torigin))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TstzspanScale wraps MEOS C function tstzspan_scale.
func TstzspanScale(s *Span, duration *Interval) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspan_scale(s._inner, duration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TstzspanShift wraps MEOS C function tstzspan_shift.
func TstzspanShift(s *Span, shift *Interval) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspan_shift(s._inner, shift._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TstzspanShiftScale wraps MEOS C function tstzspan_shift_scale.
func TstzspanShiftScale(s *Span, shift *Interval, duration *Interval) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspan_shift_scale(s._inner, shift._inner, duration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TstzspanTprecision wraps MEOS C function tstzspan_tprecision.
func TstzspanTprecision(s *Span, duration *Interval, torigin int64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspan_tprecision(s._inner, duration._inner, C.TimestampTz(torigin))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TstzspansetScale wraps MEOS C function tstzspanset_scale.
func TstzspansetScale(ss *SpanSet, duration *Interval) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspanset_scale(ss._inner, duration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// TstzspansetShift wraps MEOS C function tstzspanset_shift.
func TstzspansetShift(ss *SpanSet, shift *Interval) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspanset_shift(ss._inner, shift._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// TstzspansetShiftScale wraps MEOS C function tstzspanset_shift_scale.
func TstzspansetShiftScale(ss *SpanSet, shift *Interval, duration *Interval) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspanset_shift_scale(ss._inner, shift._inner, duration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// TstzspansetTprecision wraps MEOS C function tstzspanset_tprecision.
func TstzspansetTprecision(ss *SpanSet, duration *Interval, torigin int64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspanset_tprecision(ss._inner, duration._inner, C.TimestampTz(torigin))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// SetCmp wraps MEOS C function set_cmp.
func SetCmp(s1 *Set, s2 *Set) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.set_cmp(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// SetEq wraps MEOS C function set_eq.
func SetEq(s1 *Set, s2 *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.set_eq(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SetGe wraps MEOS C function set_ge.
func SetGe(s1 *Set, s2 *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.set_ge(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SetGt wraps MEOS C function set_gt.
func SetGt(s1 *Set, s2 *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.set_gt(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SetLe wraps MEOS C function set_le.
func SetLe(s1 *Set, s2 *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.set_le(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SetLt wraps MEOS C function set_lt.
func SetLt(s1 *Set, s2 *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.set_lt(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SetNe wraps MEOS C function set_ne.
func SetNe(s1 *Set, s2 *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.set_ne(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SetSortkey wraps MEOS C function set_sortkey.
func SetSortkey(s *Set, size unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.set_sortkey(s._inner, (*C.size_t)(unsafe.Pointer(size)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SpanCmp wraps MEOS C function span_cmp.
func SpanCmp(s1 *Span, s2 *Span) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.span_cmp(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// SpanEq wraps MEOS C function span_eq.
func SpanEq(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_eq(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpanGe wraps MEOS C function span_ge.
func SpanGe(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_ge(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpanGt wraps MEOS C function span_gt.
func SpanGt(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_gt(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpanLe wraps MEOS C function span_le.
func SpanLe(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_le(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpanLt wraps MEOS C function span_lt.
func SpanLt(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_lt(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpanNe wraps MEOS C function span_ne.
func SpanNe(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.span_ne(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpanSortkey wraps MEOS C function span_sortkey.
func SpanSortkey(s *Span, size unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.span_sortkey(s._inner, (*C.size_t)(unsafe.Pointer(size)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SpansetCmp wraps MEOS C function spanset_cmp.
func SpansetCmp(ss1 *SpanSet, ss2 *SpanSet) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_cmp(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// SpansetEq wraps MEOS C function spanset_eq.
func SpansetEq(ss1 *SpanSet, ss2 *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_eq(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpansetGe wraps MEOS C function spanset_ge.
func SpansetGe(ss1 *SpanSet, ss2 *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_ge(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpansetGt wraps MEOS C function spanset_gt.
func SpansetGt(ss1 *SpanSet, ss2 *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_gt(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpansetLe wraps MEOS C function spanset_le.
func SpansetLe(ss1 *SpanSet, ss2 *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_le(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpansetLt wraps MEOS C function spanset_lt.
func SpansetLt(ss1 *SpanSet, ss2 *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_lt(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpansetNe wraps MEOS C function spanset_ne.
func SpansetNe(ss1 *SpanSet, ss2 *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_ne(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SpansetSortkey wraps MEOS C function spanset_sortkey.
func SpansetSortkey(ss *SpanSet, size unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_sortkey(ss._inner, (*C.size_t)(unsafe.Pointer(size)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SetSpans wraps MEOS C function set_spans.
func SetSpans(s *Set, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.set_spans(s._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SetMergeEachNSpans wraps MEOS C function set_merge_each_n_spans.
func SetMergeEachNSpans(s *Set, elems_per_span int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_elems_per_span int32
	if _n_elems_per_span, _err = Int32Of(elems_per_span, "SetMergeEachNSpans(elems_per_span)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.set_merge_each_n_spans(s._inner, C.int(_n_elems_per_span), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SetMergeNSpans wraps MEOS C function set_merge_n_spans.
func SetMergeNSpans(s *Set, span_count int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_span_count int32
	if _n_span_count, _err = Int32Of(span_count, "SetMergeNSpans(span_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.set_merge_n_spans(s._inner, C.int(_n_span_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SetMergeQuerySpans wraps MEOS C function set_merge_query_spans.
func SetMergeQuerySpans(s *Set, query *Span, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.set_merge_query_spans(s._inner, query._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SetSplitEachNSpans wraps MEOS C function set_split_each_n_spans.
func SetSplitEachNSpans(s *Set, elems_per_span int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_elems_per_span int32
	if _n_elems_per_span, _err = Int32Of(elems_per_span, "SetSplitEachNSpans(elems_per_span)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.set_split_each_n_spans(s._inner, C.int(_n_elems_per_span), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SetSplitNSpans wraps MEOS C function set_split_n_spans.
func SetSplitNSpans(s *Set, span_count int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_span_count int32
	if _n_span_count, _err = Int32Of(span_count, "SetSplitNSpans(span_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.set_split_n_spans(s._inner, C.int(_n_span_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SpansetSpans wraps MEOS C function spanset_spans.
func SpansetSpans(ss *SpanSet, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_spans(ss._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SpansetMergeEachNSpans wraps MEOS C function spanset_merge_each_n_spans.
func SpansetMergeEachNSpans(ss *SpanSet, elems_per_span int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_elems_per_span int32
	if _n_elems_per_span, _err = Int32Of(elems_per_span, "SpansetMergeEachNSpans(elems_per_span)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.spanset_merge_each_n_spans(ss._inner, C.int(_n_elems_per_span), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SpansetMergeNSpans wraps MEOS C function spanset_merge_n_spans.
func SpansetMergeNSpans(ss *SpanSet, span_count int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_span_count int32
	if _n_span_count, _err = Int32Of(span_count, "SpansetMergeNSpans(span_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.spanset_merge_n_spans(ss._inner, C.int(_n_span_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SpansetMergeQuerySpans wraps MEOS C function spanset_merge_query_spans.
func SpansetMergeQuerySpans(ss *SpanSet, query *Span, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_merge_query_spans(ss._inner, query._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SpansetSplitEachNSpans wraps MEOS C function spanset_split_each_n_spans.
func SpansetSplitEachNSpans(ss *SpanSet, elems_per_span int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_elems_per_span int32
	if _n_elems_per_span, _err = Int32Of(elems_per_span, "SpansetSplitEachNSpans(elems_per_span)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.spanset_split_each_n_spans(ss._inner, C.int(_n_elems_per_span), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SpansetSplitNSpans wraps MEOS C function spanset_split_n_spans.
func SpansetSplitNSpans(ss *SpanSet, span_count int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_span_count int32
	if _n_span_count, _err = Int32Of(span_count, "SpansetSplitNSpans(span_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.spanset_split_n_spans(ss._inner, C.int(_n_span_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// AdjacentSpanBigint wraps MEOS C function adjacent_span_bigint.
func AdjacentSpanBigint(s *Span, i int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_span_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentSpanDate wraps MEOS C function adjacent_span_date.
func AdjacentSpanDate(s *Span, d int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_span_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentSpanFloat wraps MEOS C function adjacent_span_float.
func AdjacentSpanFloat(s *Span, d float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_span_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentSpanInt wraps MEOS C function adjacent_span_int.
func AdjacentSpanInt(s *Span, i int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_span_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentSpanSpan wraps MEOS C function adjacent_span_span.
func AdjacentSpanSpan(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_span_span(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentSpanSpanset wraps MEOS C function adjacent_span_spanset.
func AdjacentSpanSpanset(s *Span, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_span_spanset(s._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentSpanTimestamptz wraps MEOS C function adjacent_span_timestamptz.
func AdjacentSpanTimestamptz(s *Span, t int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_span_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentBigintSpan wraps MEOS C function adjacent_bigint_span.
func AdjacentBigintSpan(i int64, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_bigint_span(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentBigintSpanset wraps MEOS C function adjacent_bigint_spanset.
func AdjacentBigintSpanset(i int64, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_bigint_spanset(C.int64_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentDateSpan wraps MEOS C function adjacent_date_span.
func AdjacentDateSpan(d int32, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_date_span(C.DateADT(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentDateSpanset wraps MEOS C function adjacent_date_spanset.
func AdjacentDateSpanset(d int32, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_date_spanset(C.DateADT(d), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentFloatSpan wraps MEOS C function adjacent_float_span.
func AdjacentFloatSpan(d float64, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_float_span(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentFloatSpanset wraps MEOS C function adjacent_float_spanset.
func AdjacentFloatSpanset(d float64, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_float_spanset(C.double(d), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentIntSpan wraps MEOS C function adjacent_int_span.
func AdjacentIntSpan(i int32, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_int_span(C.int32_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentIntSpanset wraps MEOS C function adjacent_int_spanset.
func AdjacentIntSpanset(i int32, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_int_spanset(C.int32_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentTimestamptzSpan wraps MEOS C function adjacent_timestamptz_span.
func AdjacentTimestamptzSpan(t int64, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_timestamptz_span(C.TimestampTz(t), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentTimestamptzSpanset wraps MEOS C function adjacent_timestamptz_spanset.
func AdjacentTimestamptzSpanset(t int64, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_timestamptz_spanset(C.TimestampTz(t), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentSpansetBigint wraps MEOS C function adjacent_spanset_bigint.
func AdjacentSpansetBigint(ss *SpanSet, i int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_spanset_bigint(ss._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentSpansetDate wraps MEOS C function adjacent_spanset_date.
func AdjacentSpansetDate(ss *SpanSet, d int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_spanset_date(ss._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentSpansetFloat wraps MEOS C function adjacent_spanset_float.
func AdjacentSpansetFloat(ss *SpanSet, d float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_spanset_float(ss._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentSpansetInt wraps MEOS C function adjacent_spanset_int.
func AdjacentSpansetInt(ss *SpanSet, i int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_spanset_int(ss._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentSpansetTimestamptz wraps MEOS C function adjacent_spanset_timestamptz.
func AdjacentSpansetTimestamptz(ss *SpanSet, t int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_spanset_timestamptz(ss._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentSpansetSpan wraps MEOS C function adjacent_spanset_span.
func AdjacentSpansetSpan(ss *SpanSet, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_spanset_span(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentSpansetSpanset wraps MEOS C function adjacent_spanset_spanset.
func AdjacentSpansetSpanset(ss1 *SpanSet, ss2 *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_spanset_spanset(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedBigintSet wraps MEOS C function contained_bigint_set.
func ContainedBigintSet(i int64, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_bigint_set(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedBigintSpan wraps MEOS C function contained_bigint_span.
func ContainedBigintSpan(i int64, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_bigint_span(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedBigintSpanset wraps MEOS C function contained_bigint_spanset.
func ContainedBigintSpanset(i int64, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_bigint_spanset(C.int64_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedDateSet wraps MEOS C function contained_date_set.
func ContainedDateSet(d int32, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_date_set(C.DateADT(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedDateSpan wraps MEOS C function contained_date_span.
func ContainedDateSpan(d int32, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_date_span(C.DateADT(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedDateSpanset wraps MEOS C function contained_date_spanset.
func ContainedDateSpanset(d int32, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_date_spanset(C.DateADT(d), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedFloatSet wraps MEOS C function contained_float_set.
func ContainedFloatSet(d float64, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_float_set(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedFloatSpan wraps MEOS C function contained_float_span.
func ContainedFloatSpan(d float64, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_float_span(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedFloatSpanset wraps MEOS C function contained_float_spanset.
func ContainedFloatSpanset(d float64, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_float_spanset(C.double(d), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedIntSet wraps MEOS C function contained_int_set.
func ContainedIntSet(i int32, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_int_set(C.int32_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedIntSpan wraps MEOS C function contained_int_span.
func ContainedIntSpan(i int32, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_int_span(C.int32_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedIntSpanset wraps MEOS C function contained_int_spanset.
func ContainedIntSpanset(i int32, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_int_spanset(C.int32_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedSetSet wraps MEOS C function contained_set_set.
func ContainedSetSet(s1 *Set, s2 *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_set_set(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedSpanSpan wraps MEOS C function contained_span_span.
func ContainedSpanSpan(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_span_span(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedSpanSpanset wraps MEOS C function contained_span_spanset.
func ContainedSpanSpanset(s *Span, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_span_spanset(s._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedSpansetSpan wraps MEOS C function contained_spanset_span.
func ContainedSpansetSpan(ss *SpanSet, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_spanset_span(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedSpansetSpanset wraps MEOS C function contained_spanset_spanset.
func ContainedSpansetSpanset(ss1 *SpanSet, ss2 *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_spanset_spanset(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTextSet wraps MEOS C function contained_text_set.
func ContainedTextSet(txt string, s *Set) (_r0 bool, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.contained_text_set(_c_txt, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTimestamptzSet wraps MEOS C function contained_timestamptz_set.
func ContainedTimestamptzSet(t int64, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_timestamptz_set(C.TimestampTz(t), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTimestamptzSpan wraps MEOS C function contained_timestamptz_span.
func ContainedTimestamptzSpan(t int64, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_timestamptz_span(C.TimestampTz(t), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTimestamptzSpanset wraps MEOS C function contained_timestamptz_spanset.
func ContainedTimestamptzSpanset(t int64, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_timestamptz_spanset(C.TimestampTz(t), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSetBigint wraps MEOS C function contains_set_bigint.
func ContainsSetBigint(s *Set, i int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_set_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSetDate wraps MEOS C function contains_set_date.
func ContainsSetDate(s *Set, d int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_set_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSetFloat wraps MEOS C function contains_set_float.
func ContainsSetFloat(s *Set, d float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_set_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSetInt wraps MEOS C function contains_set_int.
func ContainsSetInt(s *Set, i int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_set_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSetSet wraps MEOS C function contains_set_set.
func ContainsSetSet(s1 *Set, s2 *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_set_set(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSetText wraps MEOS C function contains_set_text.
func ContainsSetText(s *Set, t string) (_r0 bool, _err error) {
	_c_t := cText(t)
	defer C.free(unsafe.Pointer(_c_t))
	C.meos_errno_reset()
	_cret := C.contains_set_text(s._inner, _c_t)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSetTimestamptz wraps MEOS C function contains_set_timestamptz.
func ContainsSetTimestamptz(s *Set, t int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_set_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSpanBigint wraps MEOS C function contains_span_bigint.
func ContainsSpanBigint(s *Span, i int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_span_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSpanDate wraps MEOS C function contains_span_date.
func ContainsSpanDate(s *Span, d int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_span_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSpanFloat wraps MEOS C function contains_span_float.
func ContainsSpanFloat(s *Span, d float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_span_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSpanInt wraps MEOS C function contains_span_int.
func ContainsSpanInt(s *Span, i int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_span_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSpanSpan wraps MEOS C function contains_span_span.
func ContainsSpanSpan(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_span_span(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSpanSpanset wraps MEOS C function contains_span_spanset.
func ContainsSpanSpanset(s *Span, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_span_spanset(s._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSpanTimestamptz wraps MEOS C function contains_span_timestamptz.
func ContainsSpanTimestamptz(s *Span, t int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_span_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSpansetBigint wraps MEOS C function contains_spanset_bigint.
func ContainsSpansetBigint(ss *SpanSet, i int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_spanset_bigint(ss._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSpansetDate wraps MEOS C function contains_spanset_date.
func ContainsSpansetDate(ss *SpanSet, d int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_spanset_date(ss._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSpansetFloat wraps MEOS C function contains_spanset_float.
func ContainsSpansetFloat(ss *SpanSet, d float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_spanset_float(ss._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSpansetInt wraps MEOS C function contains_spanset_int.
func ContainsSpansetInt(ss *SpanSet, i int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_spanset_int(ss._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSpansetSpan wraps MEOS C function contains_spanset_span.
func ContainsSpansetSpan(ss *SpanSet, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_spanset_span(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSpansetSpanset wraps MEOS C function contains_spanset_spanset.
func ContainsSpansetSpanset(ss1 *SpanSet, ss2 *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_spanset_spanset(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsSpansetTimestamptz wraps MEOS C function contains_spanset_timestamptz.
func ContainsSpansetTimestamptz(ss *SpanSet, t int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_spanset_timestamptz(ss._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsSetSet wraps MEOS C function overlaps_set_set.
func OverlapsSetSet(s1 *Set, s2 *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_set_set(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsSpanSpan wraps MEOS C function overlaps_span_span.
func OverlapsSpanSpan(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_span_span(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsSpanSpanset wraps MEOS C function overlaps_span_spanset.
func OverlapsSpanSpanset(s *Span, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_span_spanset(s._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsSpansetSpan wraps MEOS C function overlaps_spanset_span.
func OverlapsSpansetSpan(ss *SpanSet, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_spanset_span(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsSpansetSpanset wraps MEOS C function overlaps_spanset_spanset.
func OverlapsSpansetSpanset(ss1 *SpanSet, ss2 *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_spanset_spanset(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SameSpanSpan wraps MEOS C function same_span_span.
func SameSpanSpan(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.same_span_span(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterDateSet wraps MEOS C function after_date_set.
func AfterDateSet(d int32, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_date_set(C.DateADT(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterDateSpan wraps MEOS C function after_date_span.
func AfterDateSpan(d int32, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_date_span(C.DateADT(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterDateSpanset wraps MEOS C function after_date_spanset.
func AfterDateSpanset(d int32, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_date_spanset(C.DateADT(d), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterSetDate wraps MEOS C function after_set_date.
func AfterSetDate(s *Set, d int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_set_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterSetTimestamptz wraps MEOS C function after_set_timestamptz.
func AfterSetTimestamptz(s *Set, t int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_set_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterSpanDate wraps MEOS C function after_span_date.
func AfterSpanDate(s *Span, d int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_span_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterSpanTimestamptz wraps MEOS C function after_span_timestamptz.
func AfterSpanTimestamptz(s *Span, t int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_span_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterSpansetDate wraps MEOS C function after_spanset_date.
func AfterSpansetDate(ss *SpanSet, d int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_spanset_date(ss._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterSpansetTimestamptz wraps MEOS C function after_spanset_timestamptz.
func AfterSpansetTimestamptz(ss *SpanSet, t int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_spanset_timestamptz(ss._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterTimestamptzSet wraps MEOS C function after_timestamptz_set.
func AfterTimestamptzSet(t int64, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_timestamptz_set(C.TimestampTz(t), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterTimestamptzSpan wraps MEOS C function after_timestamptz_span.
func AfterTimestamptzSpan(t int64, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_timestamptz_span(C.TimestampTz(t), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterTimestamptzSpanset wraps MEOS C function after_timestamptz_spanset.
func AfterTimestamptzSpanset(t int64, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_timestamptz_spanset(C.TimestampTz(t), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeDateSet wraps MEOS C function before_date_set.
func BeforeDateSet(d int32, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_date_set(C.DateADT(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeDateSpan wraps MEOS C function before_date_span.
func BeforeDateSpan(d int32, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_date_span(C.DateADT(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeDateSpanset wraps MEOS C function before_date_spanset.
func BeforeDateSpanset(d int32, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_date_spanset(C.DateADT(d), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeSetDate wraps MEOS C function before_set_date.
func BeforeSetDate(s *Set, d int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_set_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeSetTimestamptz wraps MEOS C function before_set_timestamptz.
func BeforeSetTimestamptz(s *Set, t int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_set_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeSpanDate wraps MEOS C function before_span_date.
func BeforeSpanDate(s *Span, d int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_span_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeSpanTimestamptz wraps MEOS C function before_span_timestamptz.
func BeforeSpanTimestamptz(s *Span, t int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_span_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeSpansetDate wraps MEOS C function before_spanset_date.
func BeforeSpansetDate(ss *SpanSet, d int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_spanset_date(ss._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeSpansetTimestamptz wraps MEOS C function before_spanset_timestamptz.
func BeforeSpansetTimestamptz(ss *SpanSet, t int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_spanset_timestamptz(ss._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeTimestamptzSet wraps MEOS C function before_timestamptz_set.
func BeforeTimestamptzSet(t int64, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_timestamptz_set(C.TimestampTz(t), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeTimestamptzSpan wraps MEOS C function before_timestamptz_span.
func BeforeTimestamptzSpan(t int64, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_timestamptz_span(C.TimestampTz(t), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeTimestamptzSpanset wraps MEOS C function before_timestamptz_spanset.
func BeforeTimestamptzSpanset(t int64, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_timestamptz_spanset(C.TimestampTz(t), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftBigintSet wraps MEOS C function left_bigint_set.
func LeftBigintSet(i int64, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_bigint_set(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftBigintSpan wraps MEOS C function left_bigint_span.
func LeftBigintSpan(i int64, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_bigint_span(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftBigintSpanset wraps MEOS C function left_bigint_spanset.
func LeftBigintSpanset(i int64, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_bigint_spanset(C.int64_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftFloatSet wraps MEOS C function left_float_set.
func LeftFloatSet(d float64, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_float_set(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftFloatSpan wraps MEOS C function left_float_span.
func LeftFloatSpan(d float64, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_float_span(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftFloatSpanset wraps MEOS C function left_float_spanset.
func LeftFloatSpanset(d float64, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_float_spanset(C.double(d), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftIntSet wraps MEOS C function left_int_set.
func LeftIntSet(i int32, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_int_set(C.int32_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftIntSpan wraps MEOS C function left_int_span.
func LeftIntSpan(i int32, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_int_span(C.int32_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftIntSpanset wraps MEOS C function left_int_spanset.
func LeftIntSpanset(i int32, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_int_spanset(C.int32_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftSetBigint wraps MEOS C function left_set_bigint.
func LeftSetBigint(s *Set, i int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_set_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftSetFloat wraps MEOS C function left_set_float.
func LeftSetFloat(s *Set, d float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_set_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftSetInt wraps MEOS C function left_set_int.
func LeftSetInt(s *Set, i int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_set_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftSetSet wraps MEOS C function left_set_set.
func LeftSetSet(s1 *Set, s2 *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_set_set(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftSetText wraps MEOS C function left_set_text.
func LeftSetText(s *Set, txt string) (_r0 bool, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.left_set_text(s._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftSpanBigint wraps MEOS C function left_span_bigint.
func LeftSpanBigint(s *Span, i int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_span_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftSpanFloat wraps MEOS C function left_span_float.
func LeftSpanFloat(s *Span, d float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_span_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftSpanInt wraps MEOS C function left_span_int.
func LeftSpanInt(s *Span, i int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_span_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftSpanSpan wraps MEOS C function left_span_span.
func LeftSpanSpan(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_span_span(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftSpanSpanset wraps MEOS C function left_span_spanset.
func LeftSpanSpanset(s *Span, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_span_spanset(s._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftSpansetBigint wraps MEOS C function left_spanset_bigint.
func LeftSpansetBigint(ss *SpanSet, i int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_spanset_bigint(ss._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftSpansetFloat wraps MEOS C function left_spanset_float.
func LeftSpansetFloat(ss *SpanSet, d float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_spanset_float(ss._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftSpansetInt wraps MEOS C function left_spanset_int.
func LeftSpansetInt(ss *SpanSet, i int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_spanset_int(ss._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftSpansetSpan wraps MEOS C function left_spanset_span.
func LeftSpansetSpan(ss *SpanSet, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_spanset_span(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftSpansetSpanset wraps MEOS C function left_spanset_spanset.
func LeftSpansetSpanset(ss1 *SpanSet, ss2 *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_spanset_spanset(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftTextSet wraps MEOS C function left_text_set.
func LeftTextSet(txt string, s *Set) (_r0 bool, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.left_text_set(_c_txt, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterDateSet wraps MEOS C function overafter_date_set.
func OverafterDateSet(d int32, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_date_set(C.DateADT(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterDateSpan wraps MEOS C function overafter_date_span.
func OverafterDateSpan(d int32, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_date_span(C.DateADT(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterDateSpanset wraps MEOS C function overafter_date_spanset.
func OverafterDateSpanset(d int32, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_date_spanset(C.DateADT(d), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterSetDate wraps MEOS C function overafter_set_date.
func OverafterSetDate(s *Set, d int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_set_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterSetTimestamptz wraps MEOS C function overafter_set_timestamptz.
func OverafterSetTimestamptz(s *Set, t int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_set_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterSpanDate wraps MEOS C function overafter_span_date.
func OverafterSpanDate(s *Span, d int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_span_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterSpanTimestamptz wraps MEOS C function overafter_span_timestamptz.
func OverafterSpanTimestamptz(s *Span, t int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_span_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterSpansetDate wraps MEOS C function overafter_spanset_date.
func OverafterSpansetDate(ss *SpanSet, d int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_spanset_date(ss._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterSpansetTimestamptz wraps MEOS C function overafter_spanset_timestamptz.
func OverafterSpansetTimestamptz(ss *SpanSet, t int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_spanset_timestamptz(ss._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterTimestamptzSet wraps MEOS C function overafter_timestamptz_set.
func OverafterTimestamptzSet(t int64, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_timestamptz_set(C.TimestampTz(t), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterTimestamptzSpan wraps MEOS C function overafter_timestamptz_span.
func OverafterTimestamptzSpan(t int64, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_timestamptz_span(C.TimestampTz(t), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterTimestamptzSpanset wraps MEOS C function overafter_timestamptz_spanset.
func OverafterTimestamptzSpanset(t int64, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_timestamptz_spanset(C.TimestampTz(t), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeDateSet wraps MEOS C function overbefore_date_set.
func OverbeforeDateSet(d int32, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_date_set(C.DateADT(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeDateSpan wraps MEOS C function overbefore_date_span.
func OverbeforeDateSpan(d int32, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_date_span(C.DateADT(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeDateSpanset wraps MEOS C function overbefore_date_spanset.
func OverbeforeDateSpanset(d int32, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_date_spanset(C.DateADT(d), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeSetDate wraps MEOS C function overbefore_set_date.
func OverbeforeSetDate(s *Set, d int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_set_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeSetTimestamptz wraps MEOS C function overbefore_set_timestamptz.
func OverbeforeSetTimestamptz(s *Set, t int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_set_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeSpanDate wraps MEOS C function overbefore_span_date.
func OverbeforeSpanDate(s *Span, d int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_span_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeSpanTimestamptz wraps MEOS C function overbefore_span_timestamptz.
func OverbeforeSpanTimestamptz(s *Span, t int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_span_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeSpansetDate wraps MEOS C function overbefore_spanset_date.
func OverbeforeSpansetDate(ss *SpanSet, d int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_spanset_date(ss._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeSpansetTimestamptz wraps MEOS C function overbefore_spanset_timestamptz.
func OverbeforeSpansetTimestamptz(ss *SpanSet, t int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_spanset_timestamptz(ss._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeTimestamptzSet wraps MEOS C function overbefore_timestamptz_set.
func OverbeforeTimestamptzSet(t int64, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_timestamptz_set(C.TimestampTz(t), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeTimestamptzSpan wraps MEOS C function overbefore_timestamptz_span.
func OverbeforeTimestamptzSpan(t int64, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_timestamptz_span(C.TimestampTz(t), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeTimestamptzSpanset wraps MEOS C function overbefore_timestamptz_spanset.
func OverbeforeTimestamptzSpanset(t int64, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_timestamptz_spanset(C.TimestampTz(t), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftBigintSet wraps MEOS C function overleft_bigint_set.
func OverleftBigintSet(i int64, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_bigint_set(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftBigintSpan wraps MEOS C function overleft_bigint_span.
func OverleftBigintSpan(i int64, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_bigint_span(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftBigintSpanset wraps MEOS C function overleft_bigint_spanset.
func OverleftBigintSpanset(i int64, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_bigint_spanset(C.int64_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftFloatSet wraps MEOS C function overleft_float_set.
func OverleftFloatSet(d float64, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_float_set(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftFloatSpan wraps MEOS C function overleft_float_span.
func OverleftFloatSpan(d float64, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_float_span(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftFloatSpanset wraps MEOS C function overleft_float_spanset.
func OverleftFloatSpanset(d float64, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_float_spanset(C.double(d), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftIntSet wraps MEOS C function overleft_int_set.
func OverleftIntSet(i int32, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_int_set(C.int32_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftIntSpan wraps MEOS C function overleft_int_span.
func OverleftIntSpan(i int32, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_int_span(C.int32_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftIntSpanset wraps MEOS C function overleft_int_spanset.
func OverleftIntSpanset(i int32, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_int_spanset(C.int32_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftSetBigint wraps MEOS C function overleft_set_bigint.
func OverleftSetBigint(s *Set, i int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_set_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftSetFloat wraps MEOS C function overleft_set_float.
func OverleftSetFloat(s *Set, d float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_set_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftSetInt wraps MEOS C function overleft_set_int.
func OverleftSetInt(s *Set, i int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_set_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftSetSet wraps MEOS C function overleft_set_set.
func OverleftSetSet(s1 *Set, s2 *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_set_set(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftSetText wraps MEOS C function overleft_set_text.
func OverleftSetText(s *Set, txt string) (_r0 bool, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.overleft_set_text(s._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftSpanBigint wraps MEOS C function overleft_span_bigint.
func OverleftSpanBigint(s *Span, i int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_span_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftSpanFloat wraps MEOS C function overleft_span_float.
func OverleftSpanFloat(s *Span, d float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_span_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftSpanInt wraps MEOS C function overleft_span_int.
func OverleftSpanInt(s *Span, i int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_span_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftSpanSpan wraps MEOS C function overleft_span_span.
func OverleftSpanSpan(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_span_span(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftSpanSpanset wraps MEOS C function overleft_span_spanset.
func OverleftSpanSpanset(s *Span, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_span_spanset(s._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftSpansetBigint wraps MEOS C function overleft_spanset_bigint.
func OverleftSpansetBigint(ss *SpanSet, i int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_spanset_bigint(ss._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftSpansetFloat wraps MEOS C function overleft_spanset_float.
func OverleftSpansetFloat(ss *SpanSet, d float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_spanset_float(ss._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftSpansetInt wraps MEOS C function overleft_spanset_int.
func OverleftSpansetInt(ss *SpanSet, i int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_spanset_int(ss._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftSpansetSpan wraps MEOS C function overleft_spanset_span.
func OverleftSpansetSpan(ss *SpanSet, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_spanset_span(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftSpansetSpanset wraps MEOS C function overleft_spanset_spanset.
func OverleftSpansetSpanset(ss1 *SpanSet, ss2 *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_spanset_spanset(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftTextSet wraps MEOS C function overleft_text_set.
func OverleftTextSet(txt string, s *Set) (_r0 bool, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.overleft_text_set(_c_txt, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightBigintSet wraps MEOS C function overright_bigint_set.
func OverrightBigintSet(i int64, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_bigint_set(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightBigintSpan wraps MEOS C function overright_bigint_span.
func OverrightBigintSpan(i int64, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_bigint_span(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightBigintSpanset wraps MEOS C function overright_bigint_spanset.
func OverrightBigintSpanset(i int64, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_bigint_spanset(C.int64_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightFloatSet wraps MEOS C function overright_float_set.
func OverrightFloatSet(d float64, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_float_set(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightFloatSpan wraps MEOS C function overright_float_span.
func OverrightFloatSpan(d float64, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_float_span(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightFloatSpanset wraps MEOS C function overright_float_spanset.
func OverrightFloatSpanset(d float64, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_float_spanset(C.double(d), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightIntSet wraps MEOS C function overright_int_set.
func OverrightIntSet(i int32, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_int_set(C.int32_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightIntSpan wraps MEOS C function overright_int_span.
func OverrightIntSpan(i int32, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_int_span(C.int32_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightIntSpanset wraps MEOS C function overright_int_spanset.
func OverrightIntSpanset(i int32, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_int_spanset(C.int32_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightSetBigint wraps MEOS C function overright_set_bigint.
func OverrightSetBigint(s *Set, i int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_set_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightSetFloat wraps MEOS C function overright_set_float.
func OverrightSetFloat(s *Set, d float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_set_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightSetInt wraps MEOS C function overright_set_int.
func OverrightSetInt(s *Set, i int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_set_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightSetSet wraps MEOS C function overright_set_set.
func OverrightSetSet(s1 *Set, s2 *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_set_set(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightSetText wraps MEOS C function overright_set_text.
func OverrightSetText(s *Set, txt string) (_r0 bool, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.overright_set_text(s._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightSpanBigint wraps MEOS C function overright_span_bigint.
func OverrightSpanBigint(s *Span, i int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_span_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightSpanFloat wraps MEOS C function overright_span_float.
func OverrightSpanFloat(s *Span, d float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_span_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightSpanInt wraps MEOS C function overright_span_int.
func OverrightSpanInt(s *Span, i int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_span_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightSpanSpan wraps MEOS C function overright_span_span.
func OverrightSpanSpan(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_span_span(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightSpanSpanset wraps MEOS C function overright_span_spanset.
func OverrightSpanSpanset(s *Span, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_span_spanset(s._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightSpansetBigint wraps MEOS C function overright_spanset_bigint.
func OverrightSpansetBigint(ss *SpanSet, i int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_spanset_bigint(ss._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightSpansetFloat wraps MEOS C function overright_spanset_float.
func OverrightSpansetFloat(ss *SpanSet, d float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_spanset_float(ss._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightSpansetInt wraps MEOS C function overright_spanset_int.
func OverrightSpansetInt(ss *SpanSet, i int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_spanset_int(ss._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightSpansetSpan wraps MEOS C function overright_spanset_span.
func OverrightSpansetSpan(ss *SpanSet, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_spanset_span(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightSpansetSpanset wraps MEOS C function overright_spanset_spanset.
func OverrightSpansetSpanset(ss1 *SpanSet, ss2 *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_spanset_spanset(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightTextSet wraps MEOS C function overright_text_set.
func OverrightTextSet(txt string, s *Set) (_r0 bool, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.overright_text_set(_c_txt, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightBigintSet wraps MEOS C function right_bigint_set.
func RightBigintSet(i int64, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_bigint_set(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightBigintSpan wraps MEOS C function right_bigint_span.
func RightBigintSpan(i int64, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_bigint_span(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightBigintSpanset wraps MEOS C function right_bigint_spanset.
func RightBigintSpanset(i int64, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_bigint_spanset(C.int64_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightFloatSet wraps MEOS C function right_float_set.
func RightFloatSet(d float64, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_float_set(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightFloatSpan wraps MEOS C function right_float_span.
func RightFloatSpan(d float64, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_float_span(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightFloatSpanset wraps MEOS C function right_float_spanset.
func RightFloatSpanset(d float64, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_float_spanset(C.double(d), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightIntSet wraps MEOS C function right_int_set.
func RightIntSet(i int32, s *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_int_set(C.int32_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightIntSpan wraps MEOS C function right_int_span.
func RightIntSpan(i int32, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_int_span(C.int32_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightIntSpanset wraps MEOS C function right_int_spanset.
func RightIntSpanset(i int32, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_int_spanset(C.int32_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightSetBigint wraps MEOS C function right_set_bigint.
func RightSetBigint(s *Set, i int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_set_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightSetFloat wraps MEOS C function right_set_float.
func RightSetFloat(s *Set, d float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_set_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightSetInt wraps MEOS C function right_set_int.
func RightSetInt(s *Set, i int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_set_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightSetSet wraps MEOS C function right_set_set.
func RightSetSet(s1 *Set, s2 *Set) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_set_set(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightSetText wraps MEOS C function right_set_text.
func RightSetText(s *Set, txt string) (_r0 bool, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.right_set_text(s._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightSpanBigint wraps MEOS C function right_span_bigint.
func RightSpanBigint(s *Span, i int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_span_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightSpanFloat wraps MEOS C function right_span_float.
func RightSpanFloat(s *Span, d float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_span_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightSpanInt wraps MEOS C function right_span_int.
func RightSpanInt(s *Span, i int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_span_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightSpanSpan wraps MEOS C function right_span_span.
func RightSpanSpan(s1 *Span, s2 *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_span_span(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightSpanSpanset wraps MEOS C function right_span_spanset.
func RightSpanSpanset(s *Span, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_span_spanset(s._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightSpansetBigint wraps MEOS C function right_spanset_bigint.
func RightSpansetBigint(ss *SpanSet, i int64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_spanset_bigint(ss._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightSpansetFloat wraps MEOS C function right_spanset_float.
func RightSpansetFloat(ss *SpanSet, d float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_spanset_float(ss._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightSpansetInt wraps MEOS C function right_spanset_int.
func RightSpansetInt(ss *SpanSet, i int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_spanset_int(ss._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightSpansetSpan wraps MEOS C function right_spanset_span.
func RightSpansetSpan(ss *SpanSet, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_spanset_span(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightSpansetSpanset wraps MEOS C function right_spanset_spanset.
func RightSpansetSpanset(ss1 *SpanSet, ss2 *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_spanset_spanset(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightTextSet wraps MEOS C function right_text_set.
func RightTextSet(txt string, s *Set) (_r0 bool, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.right_text_set(_c_txt, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// IntersectionBigintSet wraps MEOS C function intersection_bigint_set.
func IntersectionBigintSet(i int64, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_bigint_set(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntersectionBigintSpan wraps MEOS C function intersection_bigint_span.
func IntersectionBigintSpan(i int64, s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_bigint_span(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntersectionBigintSpanset wraps MEOS C function intersection_bigint_spanset.
func IntersectionBigintSpanset(i int64, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_bigint_spanset(C.int64_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntersectionDateSet wraps MEOS C function intersection_date_set.
func IntersectionDateSet(d int32, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_date_set(C.DateADT(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntersectionDateSpan wraps MEOS C function intersection_date_span.
func IntersectionDateSpan(d int32, s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_date_span(C.DateADT(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntersectionDateSpanset wraps MEOS C function intersection_date_spanset.
func IntersectionDateSpanset(d int32, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_date_spanset(C.DateADT(d), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntersectionFloatSet wraps MEOS C function intersection_float_set.
func IntersectionFloatSet(d float64, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_float_set(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntersectionFloatSpan wraps MEOS C function intersection_float_span.
func IntersectionFloatSpan(d float64, s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_float_span(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntersectionFloatSpanset wraps MEOS C function intersection_float_spanset.
func IntersectionFloatSpanset(d float64, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_float_spanset(C.double(d), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntersectionIntSet wraps MEOS C function intersection_int_set.
func IntersectionIntSet(i int32, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_int_set(C.int32_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntersectionIntSpan wraps MEOS C function intersection_int_span.
func IntersectionIntSpan(i int32, s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_int_span(C.int32_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntersectionIntSpanset wraps MEOS C function intersection_int_spanset.
func IntersectionIntSpanset(i int32, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_int_spanset(C.int32_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntersectionSetBigint wraps MEOS C function intersection_set_bigint.
func IntersectionSetBigint(s *Set, i int64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_set_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntersectionSetDate wraps MEOS C function intersection_set_date.
func IntersectionSetDate(s *Set, d int32) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_set_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntersectionSetFloat wraps MEOS C function intersection_set_float.
func IntersectionSetFloat(s *Set, d float64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_set_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntersectionSetInt wraps MEOS C function intersection_set_int.
func IntersectionSetInt(s *Set, i int32) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_set_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntersectionSetSet wraps MEOS C function intersection_set_set.
func IntersectionSetSet(s1 *Set, s2 *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_set_set(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntersectionSetSpan wraps MEOS C function intersection_set_span.
func IntersectionSetSpan(set *Set, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_set_span(set._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntersectionSetSpanset wraps MEOS C function intersection_set_spanset.
func IntersectionSetSpanset(set *Set, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_set_spanset(set._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntersectionSetText wraps MEOS C function intersection_set_text.
func IntersectionSetText(s *Set, txt string) (_r0 *Set, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.intersection_set_text(s._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntersectionSetTimestamptz wraps MEOS C function intersection_set_timestamptz.
func IntersectionSetTimestamptz(s *Set, t int64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_set_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntersectionSpanBigint wraps MEOS C function intersection_span_bigint.
func IntersectionSpanBigint(s *Span, i int64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_span_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntersectionSpanDate wraps MEOS C function intersection_span_date.
func IntersectionSpanDate(s *Span, d int32) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_span_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntersectionSpanFloat wraps MEOS C function intersection_span_float.
func IntersectionSpanFloat(s *Span, d float64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_span_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntersectionSpanInt wraps MEOS C function intersection_span_int.
func IntersectionSpanInt(s *Span, i int32) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_span_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntersectionSpanSet wraps MEOS C function intersection_span_set.
func IntersectionSpanSet(s *Span, set *Set) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_span_set(s._inner, set._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntersectionSpanSpan wraps MEOS C function intersection_span_span.
func IntersectionSpanSpan(s1 *Span, s2 *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_span_span(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntersectionSpanSpanset wraps MEOS C function intersection_span_spanset.
func IntersectionSpanSpanset(s *Span, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_span_spanset(s._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntersectionSpanTimestamptz wraps MEOS C function intersection_span_timestamptz.
func IntersectionSpanTimestamptz(s *Span, t int64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_span_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntersectionSpansetBigint wraps MEOS C function intersection_spanset_bigint.
func IntersectionSpansetBigint(ss *SpanSet, i int64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_spanset_bigint(ss._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntersectionSpansetDate wraps MEOS C function intersection_spanset_date.
func IntersectionSpansetDate(ss *SpanSet, d int32) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_spanset_date(ss._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntersectionSpansetFloat wraps MEOS C function intersection_spanset_float.
func IntersectionSpansetFloat(ss *SpanSet, d float64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_spanset_float(ss._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntersectionSpansetInt wraps MEOS C function intersection_spanset_int.
func IntersectionSpansetInt(ss *SpanSet, i int32) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_spanset_int(ss._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntersectionSpansetSet wraps MEOS C function intersection_spanset_set.
func IntersectionSpansetSet(ss *SpanSet, set *Set) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_spanset_set(ss._inner, set._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntersectionSpansetSpan wraps MEOS C function intersection_spanset_span.
func IntersectionSpansetSpan(ss *SpanSet, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_spanset_span(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntersectionSpansetSpanset wraps MEOS C function intersection_spanset_spanset.
func IntersectionSpansetSpanset(ss1 *SpanSet, ss2 *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_spanset_spanset(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntersectionSpansetTimestamptz wraps MEOS C function intersection_spanset_timestamptz.
func IntersectionSpansetTimestamptz(ss *SpanSet, t int64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_spanset_timestamptz(ss._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// IntersectionTextSet wraps MEOS C function intersection_text_set.
func IntersectionTextSet(txt string, s *Set) (_r0 *Set, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.intersection_text_set(_c_txt, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntersectionTimestamptzSet wraps MEOS C function intersection_timestamptz_set.
func IntersectionTimestamptzSet(t int64, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_timestamptz_set(C.TimestampTz(t), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntersectionTimestamptzSpan wraps MEOS C function intersection_timestamptz_span.
func IntersectionTimestamptzSpan(t int64, s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_timestamptz_span(C.TimestampTz(t), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntersectionTimestamptzSpanset wraps MEOS C function intersection_timestamptz_spanset.
func IntersectionTimestamptzSpanset(t int64, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_timestamptz_spanset(C.TimestampTz(t), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusBigintSet wraps MEOS C function minus_bigint_set.
func MinusBigintSet(i int64, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_bigint_set(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// MinusBigintSpan wraps MEOS C function minus_bigint_span.
func MinusBigintSpan(i int64, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_bigint_span(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusBigintSpanset wraps MEOS C function minus_bigint_spanset.
func MinusBigintSpanset(i int64, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_bigint_spanset(C.int64_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusDateSet wraps MEOS C function minus_date_set.
func MinusDateSet(d int32, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_date_set(C.DateADT(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// MinusDateSpan wraps MEOS C function minus_date_span.
func MinusDateSpan(d int32, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_date_span(C.DateADT(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusDateSpanset wraps MEOS C function minus_date_spanset.
func MinusDateSpanset(d int32, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_date_spanset(C.DateADT(d), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusFloatSet wraps MEOS C function minus_float_set.
func MinusFloatSet(d float64, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_float_set(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// MinusFloatSpan wraps MEOS C function minus_float_span.
func MinusFloatSpan(d float64, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_float_span(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusFloatSpanset wraps MEOS C function minus_float_spanset.
func MinusFloatSpanset(d float64, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_float_spanset(C.double(d), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusIntSet wraps MEOS C function minus_int_set.
func MinusIntSet(i int32, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_int_set(C.int32_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// MinusIntSpan wraps MEOS C function minus_int_span.
func MinusIntSpan(i int32, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_int_span(C.int32_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusIntSpanset wraps MEOS C function minus_int_spanset.
func MinusIntSpanset(i int32, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_int_spanset(C.int32_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSetBigint wraps MEOS C function minus_set_bigint.
func MinusSetBigint(s *Set, i int64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_set_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// MinusSetDate wraps MEOS C function minus_set_date.
func MinusSetDate(s *Set, d int32) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_set_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// MinusSetFloat wraps MEOS C function minus_set_float.
func MinusSetFloat(s *Set, d float64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_set_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// MinusSetInt wraps MEOS C function minus_set_int.
func MinusSetInt(s *Set, i int32) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_set_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// MinusSetSet wraps MEOS C function minus_set_set.
func MinusSetSet(s1 *Set, s2 *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_set_set(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// MinusSetSpan wraps MEOS C function minus_set_span.
func MinusSetSpan(set *Set, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_set_span(set._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSetSpanset wraps MEOS C function minus_set_spanset.
func MinusSetSpanset(set *Set, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_set_spanset(set._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSetText wraps MEOS C function minus_set_text.
func MinusSetText(s *Set, txt string) (_r0 *Set, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.minus_set_text(s._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// MinusSetTimestamptz wraps MEOS C function minus_set_timestamptz.
func MinusSetTimestamptz(s *Set, t int64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_set_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// MinusSpanBigint wraps MEOS C function minus_span_bigint.
func MinusSpanBigint(s *Span, i int64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_span_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSpanDate wraps MEOS C function minus_span_date.
func MinusSpanDate(s *Span, d int32) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_span_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSpanFloat wraps MEOS C function minus_span_float.
func MinusSpanFloat(s *Span, d float64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_span_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSpanInt wraps MEOS C function minus_span_int.
func MinusSpanInt(s *Span, i int32) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_span_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSpanSet wraps MEOS C function minus_span_set.
func MinusSpanSet(s *Span, set *Set) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_span_set(s._inner, set._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSpanSpan wraps MEOS C function minus_span_span.
func MinusSpanSpan(s1 *Span, s2 *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_span_span(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSpanSpanset wraps MEOS C function minus_span_spanset.
func MinusSpanSpanset(s *Span, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_span_spanset(s._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSpanTimestamptz wraps MEOS C function minus_span_timestamptz.
func MinusSpanTimestamptz(s *Span, t int64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_span_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSpansetBigint wraps MEOS C function minus_spanset_bigint.
func MinusSpansetBigint(ss *SpanSet, i int64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_spanset_bigint(ss._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSpansetDate wraps MEOS C function minus_spanset_date.
func MinusSpansetDate(ss *SpanSet, d int32) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_spanset_date(ss._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSpansetFloat wraps MEOS C function minus_spanset_float.
func MinusSpansetFloat(ss *SpanSet, d float64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_spanset_float(ss._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSpansetInt wraps MEOS C function minus_spanset_int.
func MinusSpansetInt(ss *SpanSet, i int32) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_spanset_int(ss._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSpansetSet wraps MEOS C function minus_spanset_set.
func MinusSpansetSet(ss *SpanSet, set *Set) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_spanset_set(ss._inner, set._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSpansetSpan wraps MEOS C function minus_spanset_span.
func MinusSpansetSpan(ss *SpanSet, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_spanset_span(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSpansetSpanset wraps MEOS C function minus_spanset_spanset.
func MinusSpansetSpanset(ss1 *SpanSet, ss2 *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_spanset_spanset(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusSpansetTimestamptz wraps MEOS C function minus_spanset_timestamptz.
func MinusSpansetTimestamptz(ss *SpanSet, t int64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_spanset_timestamptz(ss._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusTextSet wraps MEOS C function minus_text_set.
func MinusTextSet(txt string, s *Set) (_r0 *Set, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.minus_text_set(_c_txt, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// MinusTimestamptzSet wraps MEOS C function minus_timestamptz_set.
func MinusTimestamptzSet(t int64, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_timestamptz_set(C.TimestampTz(t), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// MinusTimestamptzSpan wraps MEOS C function minus_timestamptz_span.
func MinusTimestamptzSpan(t int64, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_timestamptz_span(C.TimestampTz(t), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// MinusTimestamptzSpanset wraps MEOS C function minus_timestamptz_spanset.
func MinusTimestamptzSpanset(t int64, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.minus_timestamptz_spanset(C.TimestampTz(t), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionBigintSet wraps MEOS C function union_bigint_set.
func UnionBigintSet(i int64, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_bigint_set(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// UnionBigintSpan wraps MEOS C function union_bigint_span.
func UnionBigintSpan(i int64, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_bigint_span(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionBigintSpanset wraps MEOS C function union_bigint_spanset.
func UnionBigintSpanset(i int64, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_bigint_spanset(C.int64_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionDateSet wraps MEOS C function union_date_set.
func UnionDateSet(d int32, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_date_set(C.DateADT(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// UnionDateSpan wraps MEOS C function union_date_span.
func UnionDateSpan(d int32, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_date_span(C.DateADT(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionDateSpanset wraps MEOS C function union_date_spanset.
func UnionDateSpanset(d int32, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_date_spanset(C.DateADT(d), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionFloatSet wraps MEOS C function union_float_set.
func UnionFloatSet(d float64, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_float_set(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// UnionFloatSpan wraps MEOS C function union_float_span.
func UnionFloatSpan(d float64, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_float_span(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionFloatSpanset wraps MEOS C function union_float_spanset.
func UnionFloatSpanset(d float64, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_float_spanset(C.double(d), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionIntSet wraps MEOS C function union_int_set.
func UnionIntSet(i int32, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_int_set(C.int32_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// UnionIntSpan wraps MEOS C function union_int_span.
func UnionIntSpan(i int32, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_int_span(C.int32_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionIntSpanset wraps MEOS C function union_int_spanset.
func UnionIntSpanset(i int32, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_int_spanset(C.int32_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSetBigint wraps MEOS C function union_set_bigint.
func UnionSetBigint(s *Set, i int64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_set_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// UnionSetDate wraps MEOS C function union_set_date.
func UnionSetDate(s *Set, d int32) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_set_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// UnionSetFloat wraps MEOS C function union_set_float.
func UnionSetFloat(s *Set, d float64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_set_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// UnionSetInt wraps MEOS C function union_set_int.
func UnionSetInt(s *Set, i int32) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_set_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// UnionSetSet wraps MEOS C function union_set_set.
func UnionSetSet(s1 *Set, s2 *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_set_set(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// UnionSetSpan wraps MEOS C function union_set_span.
func UnionSetSpan(set *Set, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_set_span(set._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSetSpanset wraps MEOS C function union_set_spanset.
func UnionSetSpanset(set *Set, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_set_spanset(set._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSetText wraps MEOS C function union_set_text.
func UnionSetText(s *Set, txt string) (_r0 *Set, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.gunion_set_text(s._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// UnionSetTimestamptz wraps MEOS C function union_set_timestamptz.
func UnionSetTimestamptz(s *Set, t int64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_set_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// UnionSpanBigint wraps MEOS C function union_span_bigint.
func UnionSpanBigint(s *Span, i int64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_span_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSpanDate wraps MEOS C function union_span_date.
func UnionSpanDate(s *Span, d int32) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_span_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSpanFloat wraps MEOS C function union_span_float.
func UnionSpanFloat(s *Span, d float64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_span_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSpanInt wraps MEOS C function union_span_int.
func UnionSpanInt(s *Span, i int32) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_span_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSpanSet wraps MEOS C function union_span_set.
func UnionSpanSet(s *Span, set *Set) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_span_set(s._inner, set._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSpanSpan wraps MEOS C function union_span_span.
func UnionSpanSpan(s1 *Span, s2 *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_span_span(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSpanSpanset wraps MEOS C function union_span_spanset.
func UnionSpanSpanset(s *Span, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_span_spanset(s._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSpanTimestamptz wraps MEOS C function union_span_timestamptz.
func UnionSpanTimestamptz(s *Span, t int64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_span_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSpansetBigint wraps MEOS C function union_spanset_bigint.
func UnionSpansetBigint(ss *SpanSet, i int64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_spanset_bigint(ss._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSpansetDate wraps MEOS C function union_spanset_date.
func UnionSpansetDate(ss *SpanSet, d int32) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_spanset_date(ss._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSpansetFloat wraps MEOS C function union_spanset_float.
func UnionSpansetFloat(ss *SpanSet, d float64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_spanset_float(ss._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSpansetInt wraps MEOS C function union_spanset_int.
func UnionSpansetInt(ss *SpanSet, i int32) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_spanset_int(ss._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSpansetSet wraps MEOS C function union_spanset_set.
func UnionSpansetSet(ss *SpanSet, set *Set) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_spanset_set(ss._inner, set._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSpansetSpan wraps MEOS C function union_spanset_span.
func UnionSpansetSpan(ss *SpanSet, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_spanset_span(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSpansetSpanset wraps MEOS C function union_spanset_spanset.
func UnionSpansetSpanset(ss1 *SpanSet, ss2 *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_spanset_spanset(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionSpansetTimestamptz wraps MEOS C function union_spanset_timestamptz.
func UnionSpansetTimestamptz(ss *SpanSet, t int64) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_spanset_timestamptz(ss._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionTextSet wraps MEOS C function union_text_set.
func UnionTextSet(txt string, s *Set) (_r0 *Set, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.gunion_text_set(_c_txt, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// UnionTimestamptzSet wraps MEOS C function union_timestamptz_set.
func UnionTimestamptzSet(t int64, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_timestamptz_set(C.TimestampTz(t), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// UnionTimestamptzSpan wraps MEOS C function union_timestamptz_span.
func UnionTimestamptzSpan(t int64, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_timestamptz_span(C.TimestampTz(t), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// UnionTimestamptzSpanset wraps MEOS C function union_timestamptz_spanset.
func UnionTimestamptzSpanset(t int64, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_timestamptz_spanset(C.TimestampTz(t), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// DistanceBigintsetBigintset wraps MEOS C function distance_bigintset_bigintset.
func DistanceBigintsetBigintset(s1 *Set, s2 *Set) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_bigintset_bigintset(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// DistanceBigintsetBigintspan wraps MEOS C function distance_bigintset_bigintspan.
func DistanceBigintsetBigintspan(set *Set, s *Span) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_bigintset_bigintspan(set._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// DistanceBigintsetBigintspanset wraps MEOS C function distance_bigintset_bigintspanset.
func DistanceBigintsetBigintspanset(set *Set, ss *SpanSet) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_bigintset_bigintspanset(set._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// DistanceBigintspanBigintspan wraps MEOS C function distance_bigintspan_bigintspan.
func DistanceBigintspanBigintspan(s1 *Span, s2 *Span) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_bigintspan_bigintspan(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// DistanceBigintspansetBigintspan wraps MEOS C function distance_bigintspanset_bigintspan.
func DistanceBigintspansetBigintspan(ss *SpanSet, s *Span) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_bigintspanset_bigintspan(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// DistanceBigintspansetBigintspanset wraps MEOS C function distance_bigintspanset_bigintspanset.
func DistanceBigintspansetBigintspanset(ss1 *SpanSet, ss2 *SpanSet) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_bigintspanset_bigintspanset(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// DistanceDatesetDateset wraps MEOS C function distance_dateset_dateset.
func DistanceDatesetDateset(s1 *Set, s2 *Set) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_dateset_dateset(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// DistanceDatesetDatespan wraps MEOS C function distance_dateset_datespan.
func DistanceDatesetDatespan(set *Set, s *Span) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_dateset_datespan(set._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// DistanceDatesetDatespanset wraps MEOS C function distance_dateset_datespanset.
func DistanceDatesetDatespanset(set *Set, ss *SpanSet) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_dateset_datespanset(set._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// DistanceDatespanDatespan wraps MEOS C function distance_datespan_datespan.
func DistanceDatespanDatespan(s1 *Span, s2 *Span) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_datespan_datespan(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// DistanceDatespansetDatespan wraps MEOS C function distance_datespanset_datespan.
func DistanceDatespansetDatespan(ss *SpanSet, s *Span) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_datespanset_datespan(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// DistanceDatespansetDatespanset wraps MEOS C function distance_datespanset_datespanset.
func DistanceDatespansetDatespanset(ss1 *SpanSet, ss2 *SpanSet) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_datespanset_datespanset(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// DistanceFloatsetFloatset wraps MEOS C function distance_floatset_floatset.
func DistanceFloatsetFloatset(s1 *Set, s2 *Set) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_floatset_floatset(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// DistanceFloatsetFloatspan wraps MEOS C function distance_floatset_floatspan.
func DistanceFloatsetFloatspan(set *Set, s *Span) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_floatset_floatspan(set._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// DistanceFloatsetFloatspanset wraps MEOS C function distance_floatset_floatspanset.
func DistanceFloatsetFloatspanset(set *Set, ss *SpanSet) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_floatset_floatspanset(set._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// DistanceFloatspanFloatspan wraps MEOS C function distance_floatspan_floatspan.
func DistanceFloatspanFloatspan(s1 *Span, s2 *Span) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_floatspan_floatspan(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// DistanceFloatspansetFloatspan wraps MEOS C function distance_floatspanset_floatspan.
func DistanceFloatspansetFloatspan(ss *SpanSet, s *Span) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_floatspanset_floatspan(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// DistanceFloatspansetFloatspanset wraps MEOS C function distance_floatspanset_floatspanset.
func DistanceFloatspansetFloatspanset(ss1 *SpanSet, ss2 *SpanSet) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_floatspanset_floatspanset(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// DistanceIntsetIntset wraps MEOS C function distance_intset_intset.
func DistanceIntsetIntset(s1 *Set, s2 *Set) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_intset_intset(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DistanceIntsetIntspan wraps MEOS C function distance_intset_intspan.
func DistanceIntsetIntspan(set *Set, s *Span) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_intset_intspan(set._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DistanceIntsetIntspanset wraps MEOS C function distance_intset_intspanset.
func DistanceIntsetIntspanset(set *Set, ss *SpanSet) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_intset_intspanset(set._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DistanceIntspanIntspan wraps MEOS C function distance_intspan_intspan.
func DistanceIntspanIntspan(s1 *Span, s2 *Span) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_intspan_intspan(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DistanceIntspansetIntspan wraps MEOS C function distance_intspanset_intspan.
func DistanceIntspansetIntspan(ss *SpanSet, s *Span) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_intspanset_intspan(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DistanceIntspansetIntspanset wraps MEOS C function distance_intspanset_intspanset.
func DistanceIntspansetIntspanset(ss1 *SpanSet, ss2 *SpanSet) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_intspanset_intspanset(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DistanceSetBigint wraps MEOS C function distance_set_bigint.
func DistanceSetBigint(s *Set, i int64) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_set_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// DistanceSetDate wraps MEOS C function distance_set_date.
func DistanceSetDate(s *Set, d int32) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_set_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// DistanceSetFloat wraps MEOS C function distance_set_float.
func DistanceSetFloat(s *Set, d float64) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_set_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// DistanceSetInt wraps MEOS C function distance_set_int.
func DistanceSetInt(s *Set, i int32) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_set_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DistanceSetTimestamptz wraps MEOS C function distance_set_timestamptz.
func DistanceSetTimestamptz(s *Set, t int64) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_set_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// DistanceSpanBigint wraps MEOS C function distance_span_bigint.
func DistanceSpanBigint(s *Span, i int64) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_span_bigint(s._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// DistanceSpanDate wraps MEOS C function distance_span_date.
func DistanceSpanDate(s *Span, d int32) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_span_date(s._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// DistanceSpanFloat wraps MEOS C function distance_span_float.
func DistanceSpanFloat(s *Span, d float64) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_span_float(s._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// DistanceSpanInt wraps MEOS C function distance_span_int.
func DistanceSpanInt(s *Span, i int32) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_span_int(s._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DistanceSpanTimestamptz wraps MEOS C function distance_span_timestamptz.
func DistanceSpanTimestamptz(s *Span, t int64) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_span_timestamptz(s._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// DistanceSpansetBigint wraps MEOS C function distance_spanset_bigint.
func DistanceSpansetBigint(ss *SpanSet, i int64) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_spanset_bigint(ss._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// DistanceSpansetDate wraps MEOS C function distance_spanset_date.
func DistanceSpansetDate(ss *SpanSet, d int32) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_spanset_date(ss._inner, C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// DistanceSpansetFloat wraps MEOS C function distance_spanset_float.
func DistanceSpansetFloat(ss *SpanSet, d float64) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_spanset_float(ss._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// DistanceSpansetInt wraps MEOS C function distance_spanset_int.
func DistanceSpansetInt(ss *SpanSet, i int32) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_spanset_int(ss._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DistanceSpansetTimestamptz wraps MEOS C function distance_spanset_timestamptz.
func DistanceSpansetTimestamptz(ss *SpanSet, t int64) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_spanset_timestamptz(ss._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// DistanceTstzsetTstzset wraps MEOS C function distance_tstzset_tstzset.
func DistanceTstzsetTstzset(s1 *Set, s2 *Set) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_tstzset_tstzset(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// DistanceTstzsetTstzspan wraps MEOS C function distance_tstzset_tstzspan.
func DistanceTstzsetTstzspan(set *Set, s *Span) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_tstzset_tstzspan(set._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// DistanceTstzsetTstzspanset wraps MEOS C function distance_tstzset_tstzspanset.
func DistanceTstzsetTstzspanset(set *Set, ss *SpanSet) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_tstzset_tstzspanset(set._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// DistanceTstzspanTstzspan wraps MEOS C function distance_tstzspan_tstzspan.
func DistanceTstzspanTstzspan(s1 *Span, s2 *Span) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_tstzspan_tstzspan(s1._inner, s2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// DistanceTstzspansetTstzspan wraps MEOS C function distance_tstzspanset_tstzspan.
func DistanceTstzspansetTstzspan(ss *SpanSet, s *Span) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_tstzspanset_tstzspan(ss._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// DistanceTstzspansetTstzspanset wraps MEOS C function distance_tstzspanset_tstzspanset.
func DistanceTstzspansetTstzspanset(ss1 *SpanSet, ss2 *SpanSet) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_tstzspanset_tstzspanset(ss1._inner, ss2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// BigintExtentTransfn wraps MEOS C function bigint_extent_transfn.
func BigintExtentTransfn(state *Span, i int64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.bigint_extent_transfn(state.Inner(), C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// BigintUnionTransfn wraps MEOS C function bigint_union_transfn.
func BigintUnionTransfn(state *Set, i int64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.bigint_union_transfn(state.Inner(), C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// DateExtentTransfn wraps MEOS C function date_extent_transfn.
func DateExtentTransfn(state *Span, d int32) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.date_extent_transfn(state.Inner(), C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// DateUnionTransfn wraps MEOS C function date_union_transfn.
func DateUnionTransfn(state *Set, d int32) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.date_union_transfn(state.Inner(), C.DateADT(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// FloatExtentTransfn wraps MEOS C function float_extent_transfn.
func FloatExtentTransfn(state *Span, d float64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.float_extent_transfn(state.Inner(), C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// FloatUnionTransfn wraps MEOS C function float_union_transfn.
func FloatUnionTransfn(state *Set, d float64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.float_union_transfn(state.Inner(), C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// IntExtentTransfn wraps MEOS C function int_extent_transfn.
func IntExtentTransfn(state *Span, i int32) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.int_extent_transfn(state.Inner(), C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntUnionTransfn wraps MEOS C function int_union_transfn.
func IntUnionTransfn(state *Set, i int32) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.int_union_transfn(state.Inner(), C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// SetExtentTransfn wraps MEOS C function set_extent_transfn.
func SetExtentTransfn(state *Span, s *Set) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.set_extent_transfn(state.Inner(), s.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SetUnionCombinefn wraps MEOS C function set_union_combinefn.
func SetUnionCombinefn(state1 *Set, state2 *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.set_union_combinefn(state1.Inner(), state2.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// SetUnionFinalfn wraps MEOS C function set_union_finalfn.
func SetUnionFinalfn(state *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.set_union_finalfn(state.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// SetUnionTransfn wraps MEOS C function set_union_transfn.
func SetUnionTransfn(state *Set, s *Set) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.set_union_transfn(state.Inner(), s.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// SetstateDeserialize wraps MEOS C function setstate_deserialize.
func SetstateDeserialize(bytes unsafe.Pointer, size uint) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.setstate_deserialize((*C.uint8_t)(unsafe.Pointer(bytes)), C.size_t(size))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// SetstateSerialize wraps MEOS C function setstate_serialize.
func SetstateSerialize(state *Set, size_out unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.setstate_serialize(state._inner, (*C.size_t)(unsafe.Pointer(size_out)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// SpanExtentTransfn wraps MEOS C function span_extent_transfn.
func SpanExtentTransfn(state *Span, s *Span) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.span_extent_transfn(state.Inner(), s.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SpanUnionTransfn wraps MEOS C function span_union_transfn.
func SpanUnionTransfn(state *SpanSet, s *Span) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.span_union_transfn(state.Inner(), s.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// SpansetExtentTransfn wraps MEOS C function spanset_extent_transfn.
func SpansetExtentTransfn(state *Span, ss *SpanSet) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_extent_transfn(state.Inner(), ss.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// SpansetUnionCombinefn wraps MEOS C function spanset_union_combinefn.
func SpansetUnionCombinefn(state1 *SpanSet, state2 *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_union_combinefn(state1.Inner(), state2.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// SpansetUnionFinalfn wraps MEOS C function spanset_union_finalfn.
func SpansetUnionFinalfn(state *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_union_finalfn(state.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// SpansetUnionTransfn wraps MEOS C function spanset_union_transfn.
func SpansetUnionTransfn(state *SpanSet, ss *SpanSet) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_union_transfn(state.Inner(), ss.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// SpansetstateDeserialize wraps MEOS C function spansetstate_deserialize.
func SpansetstateDeserialize(bytes unsafe.Pointer, size uint) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.spansetstate_deserialize((*C.uint8_t)(unsafe.Pointer(bytes)), C.size_t(size))
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// SpansetstateSerialize wraps MEOS C function spansetstate_serialize.
func SpansetstateSerialize(state *SpanSet, size_out unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.spansetstate_serialize(state._inner, (*C.size_t)(unsafe.Pointer(size_out)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TextUnionTransfn wraps MEOS C function text_union_transfn.
func TextUnionTransfn(state *Set, txt string) (_r0 *Set, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.text_union_transfn(state.Inner(), _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TimestamptzExtentTransfn wraps MEOS C function timestamptz_extent_transfn.
func TimestamptzExtentTransfn(state *Span, t int64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.timestamptz_extent_transfn(state.Inner(), C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TimestamptzUnionTransfn wraps MEOS C function timestamptz_union_transfn.
func TimestamptzUnionTransfn(state *Set, t int64) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.timestamptz_union_transfn(state.Inner(), C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// BigintGetBin wraps MEOS C function bigint_get_bin.
func BigintGetBin(value int64, vsize int64, vorigin int64) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.bigint_get_bin(C.int64_t(value), C.int64_t(vsize), C.int64_t(vorigin))
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// BigintspanBins wraps MEOS C function bigintspan_bins.
func BigintspanBins(s *Span, vsize int64, vorigin int64, border_inc bool, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspan_bins(s._inner, C.int64_t(vsize), C.int64_t(vorigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// BigintspanGetBin wraps MEOS C function bigintspan_get_bin.
func BigintspanGetBin(value int64, vsize int64, vorigin int64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspan_get_bin(C.int64_t(value), C.int64_t(vsize), C.int64_t(vorigin))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// BigintspansetBins wraps MEOS C function bigintspanset_bins.
func BigintspansetBins(ss *SpanSet, vsize int64, vorigin int64, border_inc bool, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.bigintspanset_bins(ss._inner, C.int64_t(vsize), C.int64_t(vorigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// DateGetBin wraps MEOS C function date_get_bin.
func DateGetBin(d int32, duration *Interval, torigin int32) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.date_get_bin(C.DateADT(d), duration._inner, C.DateADT(torigin))
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// DatespanBins wraps MEOS C function datespan_bins.
func DatespanBins(s *Span, duration *Interval, torigin int32, border_inc bool, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.datespan_bins(s._inner, duration._inner, C.DateADT(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// DatespanGetBin wraps MEOS C function datespan_get_bin.
func DatespanGetBin(d int32, duration *Interval, torigin int32) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.datespan_get_bin(C.DateADT(d), duration._inner, C.DateADT(torigin))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// DatespansetBins wraps MEOS C function datespanset_bins.
func DatespansetBins(ss *SpanSet, duration *Interval, torigin int32, border_inc bool, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.datespanset_bins(ss._inner, duration._inner, C.DateADT(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// FloatGetBin wraps MEOS C function float_get_bin.
func FloatGetBin(value float64, vsize float64, vorigin float64) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.float_get_bin(C.double(value), C.double(vsize), C.double(vorigin))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// FloatspanBins wraps MEOS C function floatspan_bins.
func FloatspanBins(s *Span, vsize float64, vorigin float64, border_inc bool, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspan_bins(s._inner, C.double(vsize), C.double(vorigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// FloatspanGetBin wraps MEOS C function floatspan_get_bin.
func FloatspanGetBin(value float64, vsize float64, vorigin float64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspan_get_bin(C.double(value), C.double(vsize), C.double(vorigin))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// FloatspansetBins wraps MEOS C function floatspanset_bins.
func FloatspansetBins(ss *SpanSet, vsize float64, vorigin float64, border_inc bool, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.floatspanset_bins(ss._inner, C.double(vsize), C.double(vorigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntGetBin wraps MEOS C function int_get_bin.
func IntGetBin(value int32, vsize int32, vorigin int32) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.int_get_bin(C.int32_t(value), C.int32_t(vsize), C.int32_t(vorigin))
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// IntspanBins wraps MEOS C function intspan_bins.
func IntspanBins(s *Span, vsize int32, vorigin int32, border_inc bool, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intspan_bins(s._inner, C.int32_t(vsize), C.int32_t(vorigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntspanGetBin wraps MEOS C function intspan_get_bin.
func IntspanGetBin(value int32, vsize int32, vorigin int32) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intspan_get_bin(C.int32_t(value), C.int32_t(vsize), C.int32_t(vorigin))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// IntspansetBins wraps MEOS C function intspanset_bins.
func IntspansetBins(ss *SpanSet, vsize int32, vorigin int32, border_inc bool, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.intspanset_bins(ss._inner, C.int32_t(vsize), C.int32_t(vorigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TimestamptzGetBin wraps MEOS C function timestamptz_get_bin.
func TimestamptzGetBin(t int64, duration *Interval, torigin int64) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.timestamptz_get_bin(C.TimestampTz(t), duration._inner, C.TimestampTz(torigin))
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TstzspanBins wraps MEOS C function tstzspan_bins.
func TstzspanBins(s *Span, duration *Interval, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspan_bins(s._inner, duration._inner, C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TstzspanGetBin wraps MEOS C function tstzspan_get_bin.
func TstzspanGetBin(t int64, duration *Interval, torigin int64) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspan_get_bin(C.TimestampTz(t), duration._inner, C.TimestampTz(torigin))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TstzspansetBins wraps MEOS C function tstzspanset_bins.
func TstzspansetBins(ss *SpanSet, duration *Interval, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspanset_bins(ss._inner, duration._inner, C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TBOXAsHexwkb wraps MEOS C function tbox_as_hexwkb.
func TBOXAsHexwkb(bbox *TBox, variant uint8) (_r0 string, _err error) {
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.tbox_as_hexwkb(bbox._inner, C.uint8_t(variant), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// TBOXAsWKB wraps MEOS C function tbox_as_wkb.
func TBOXAsWKB(bbox *TBox, variant uint8, size_out unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_as_wkb(bbox._inner, C.uint8_t(variant), (*C.size_t)(unsafe.Pointer(size_out)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TBOXFromHexwkb wraps MEOS C function tbox_from_hexwkb.
func TBOXFromHexwkb(hexwkb string) (_r0 *TBox, _err error) {
	_c_hexwkb := C.CString(hexwkb)
	defer C.free(unsafe.Pointer(_c_hexwkb))
	C.meos_errno_reset()
	_cret := C.tbox_from_hexwkb(_c_hexwkb)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXFromWKB wraps MEOS C function tbox_from_wkb.
func TBOXFromWKB(wkb unsafe.Pointer, size uint) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_from_wkb((*C.uint8_t)(unsafe.Pointer(wkb)), C.size_t(size))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXIn wraps MEOS C function tbox_in.
func TBOXIn(str string) (_r0 *TBox, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tbox_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXOut wraps MEOS C function tbox_out.
func TBOXOut(bbox *TBox, maxdd int) (_r0 string, _err error) {
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "TBOXOut(maxdd)"); _err != nil {
		return
	}
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.tbox_out(bbox._inner, C.int(_n_maxdd), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// FloatTimestamptzToTBOX wraps MEOS C function float_timestamptz_to_tbox.
func FloatTimestamptzToTBOX(d float64, t int64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.float_timestamptz_to_tbox(C.double(d), C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// FloatTstzspanToTBOX wraps MEOS C function float_tstzspan_to_tbox.
func FloatTstzspanToTBOX(d float64, s *Span) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.float_tstzspan_to_tbox(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// IntTimestamptzToTBOX wraps MEOS C function int_timestamptz_to_tbox.
func IntTimestamptzToTBOX(i int32, t int64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.int_timestamptz_to_tbox(C.int32_t(i), C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// BigintTimestamptzToTBOX wraps MEOS C function bigint_timestamptz_to_tbox.
func BigintTimestamptzToTBOX(i int64, t int64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.bigint_timestamptz_to_tbox(C.int64_t(i), C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// IntTstzspanToTBOX wraps MEOS C function int_tstzspan_to_tbox.
func IntTstzspanToTBOX(i int32, s *Span) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.int_tstzspan_to_tbox(C.int32_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// BigintTstzspanToTBOX wraps MEOS C function bigint_tstzspan_to_tbox.
func BigintTstzspanToTBOX(i int64, s *Span) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.bigint_tstzspan_to_tbox(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// NumspanTstzspanToTBOX wraps MEOS C function numspan_tstzspan_to_tbox.
func NumspanTstzspanToTBOX(s *Span, p *Span) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.numspan_tstzspan_to_tbox(s._inner, p._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// NumspanTimestamptzToTBOX wraps MEOS C function numspan_timestamptz_to_tbox.
func NumspanTimestamptzToTBOX(span *Span, t int64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.numspan_timestamptz_to_tbox(span._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXCopy wraps MEOS C function tbox_copy.
func TBOXCopy(bbox *TBox) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_copy(bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXMake wraps MEOS C function tbox_make.
func TBOXMake(s *Span, p *Span) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_make(s.Inner(), p.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// FloatToTBOX wraps MEOS C function float_to_tbox.
func FloatToTBOX(d float64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.float_to_tbox(C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// IntToTBOX wraps MEOS C function int_to_tbox.
func IntToTBOX(i int32) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.int_to_tbox(C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// BigintToTBOX wraps MEOS C function bigint_to_tbox.
func BigintToTBOX(i int64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.bigint_to_tbox(C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// SetToTBOX wraps MEOS C function set_to_tbox.
func SetToTBOX(s *Set) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.set_to_tbox(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// SpanToTBOX wraps MEOS C function span_to_tbox.
func SpanToTBOX(s *Span) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.span_to_tbox(s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// SpansetToTBOX wraps MEOS C function spanset_to_tbox.
func SpansetToTBOX(ss *SpanSet) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.spanset_to_tbox(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXToIntspan wraps MEOS C function tbox_to_intspan.
func TBOXToIntspan(bbox *TBox) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_to_intspan(bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TBOXToBigintspan wraps MEOS C function tbox_to_bigintspan.
func TBOXToBigintspan(bbox *TBox) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_to_bigintspan(bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TBOXToFloatspan wraps MEOS C function tbox_to_floatspan.
func TBOXToFloatspan(bbox *TBox) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_to_floatspan(bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TBOXToSpan wraps MEOS C function tbox_to_span.
func TBOXToSpan(bbox *TBox) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_to_span(bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TBOXToTstzspan wraps MEOS C function tbox_to_tstzspan.
func TBOXToTstzspan(bbox *TBox) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_to_tstzspan(bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TimestamptzToTBOX wraps MEOS C function timestamptz_to_tbox.
func TimestamptzToTBOX(t int64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.timestamptz_to_tbox(C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXHash wraps MEOS C function tbox_hash.
func TBOXHash(bbox *TBox) (_r0 uint32, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_hash(bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uint32(_cret), nil
}

// TBOXHashExtended wraps MEOS C function tbox_hash_extended.
func TBOXHashExtended(bbox *TBox, seed uint64) (_r0 uint64, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_hash_extended(bbox._inner, C.uint64_t(seed))
	if _err = meosError(); _err != nil {
		return
	}
	return uint64(_cret), nil
}

// TBOXHast wraps MEOS C function tbox_hast.
func TBOXHast(bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_hast(bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXHasx wraps MEOS C function tbox_hasx.
func TBOXHasx(bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_hasx(bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXTmax wraps MEOS C function tbox_tmax.
func TBOXTmax(bbox *TBox) (_r0 bool, _r1 int64, _err error) {
	var _out_result C.TimestampTz
	C.meos_errno_reset()
	_cret := C.tbox_tmax(bbox._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int64(_out_result), nil
}

// TBOXTmaxInc wraps MEOS C function tbox_tmax_inc.
func TBOXTmaxInc(bbox *TBox) (_r0 bool, _r1 bool, _err error) {
	var _out_result C.bool
	C.meos_errno_reset()
	_cret := C.tbox_tmax_inc(bbox._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), bool(_out_result), nil
}

// TBOXTmin wraps MEOS C function tbox_tmin.
func TBOXTmin(bbox *TBox) (_r0 bool, _r1 int64, _err error) {
	var _out_result C.TimestampTz
	C.meos_errno_reset()
	_cret := C.tbox_tmin(bbox._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int64(_out_result), nil
}

// TBOXTminInc wraps MEOS C function tbox_tmin_inc.
func TBOXTminInc(bbox *TBox) (_r0 bool, _r1 bool, _err error) {
	var _out_result C.bool
	C.meos_errno_reset()
	_cret := C.tbox_tmin_inc(bbox._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), bool(_out_result), nil
}

// TBOXXmax wraps MEOS C function tbox_xmax.
func TBOXXmax(bbox *TBox) (_r0 bool, _r1 float64, _err error) {
	var _out_result C.double
	C.meos_errno_reset()
	_cret := C.tbox_xmax(bbox._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), float64(_out_result), nil
}

// TBOXXmaxInc wraps MEOS C function tbox_xmax_inc.
func TBOXXmaxInc(bbox *TBox) (_r0 bool, _r1 bool, _err error) {
	var _out_result C.bool
	C.meos_errno_reset()
	_cret := C.tbox_xmax_inc(bbox._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), bool(_out_result), nil
}

// TBOXXmin wraps MEOS C function tbox_xmin.
func TBOXXmin(bbox *TBox) (_r0 bool, _r1 float64, _err error) {
	var _out_result C.double
	C.meos_errno_reset()
	_cret := C.tbox_xmin(bbox._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), float64(_out_result), nil
}

// TBOXXminInc wraps MEOS C function tbox_xmin_inc.
func TBOXXminInc(bbox *TBox) (_r0 bool, _r1 bool, _err error) {
	var _out_result C.bool
	C.meos_errno_reset()
	_cret := C.tbox_xmin_inc(bbox._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), bool(_out_result), nil
}

// TboxfloatXmax wraps MEOS C function tboxfloat_xmax.
func TboxfloatXmax(bbox *TBox) (_r0 bool, _r1 float64, _err error) {
	var _out_result C.double
	C.meos_errno_reset()
	_cret := C.tboxfloat_xmax(bbox._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), float64(_out_result), nil
}

// TboxfloatXmin wraps MEOS C function tboxfloat_xmin.
func TboxfloatXmin(bbox *TBox) (_r0 bool, _r1 float64, _err error) {
	var _out_result C.double
	C.meos_errno_reset()
	_cret := C.tboxfloat_xmin(bbox._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), float64(_out_result), nil
}

// TboxintXmax wraps MEOS C function tboxint_xmax.
func TboxintXmax(bbox *TBox) (_r0 bool, _r1 int, _err error) {
	var _out_result C.int
	C.meos_errno_reset()
	_cret := C.tboxint_xmax(bbox._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int(_out_result), nil
}

// TboxbigintXmax wraps MEOS C function tboxbigint_xmax.
func TboxbigintXmax(bbox *TBox) (_r0 bool, _r1 int64, _err error) {
	var _out_result C.int64_t
	C.meos_errno_reset()
	_cret := C.tboxbigint_xmax(bbox._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int64(_out_result), nil
}

// TboxintXmin wraps MEOS C function tboxint_xmin.
func TboxintXmin(bbox *TBox) (_r0 bool, _r1 int, _err error) {
	var _out_result C.int
	C.meos_errno_reset()
	_cret := C.tboxint_xmin(bbox._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int(_out_result), nil
}

// TboxbigintXmin wraps MEOS C function tboxbigint_xmin.
func TboxbigintXmin(bbox *TBox) (_r0 bool, _r1 int64, _err error) {
	var _out_result C.int64_t
	C.meos_errno_reset()
	_cret := C.tboxbigint_xmin(bbox._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int64(_out_result), nil
}

// TfloatboxExpand wraps MEOS C function tfloatbox_expand.
func TfloatboxExpand(bbox *TBox, d float64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloatbox_expand(bbox._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TintboxExpand wraps MEOS C function tintbox_expand.
func TintboxExpand(bbox *TBox, i int) (_r0 *TBox, _err error) {
	var _n_i int32
	if _n_i, _err = Int32Of(i, "TintboxExpand(i)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tintbox_expand(bbox._inner, C.int(_n_i))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXExpandTime wraps MEOS C function tbox_expand_time.
func TBOXExpandTime(bbox *TBox, interv *Interval) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_expand_time(bbox._inner, interv._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXRound wraps MEOS C function tbox_round.
func TBOXRound(bbox *TBox, maxdd int) (_r0 *TBox, _err error) {
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "TBOXRound(maxdd)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tbox_round(bbox._inner, C.int(_n_maxdd))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TfloatboxScaleValue wraps MEOS C function tfloatbox_scale_value.
func TfloatboxScaleValue(bbox *TBox, width float64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloatbox_scale_value(bbox._inner, C.double(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TfloatboxShiftScaleValue wraps MEOS C function tfloatbox_shift_scale_value.
func TfloatboxShiftScaleValue(bbox *TBox, shift float64, width float64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloatbox_shift_scale_value(bbox._inner, C.double(shift), C.double(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TfloatboxShiftValue wraps MEOS C function tfloatbox_shift_value.
func TfloatboxShiftValue(bbox *TBox, shift float64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloatbox_shift_value(bbox._inner, C.double(shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TintboxScaleValue wraps MEOS C function tintbox_scale_value.
func TintboxScaleValue(bbox *TBox, width int) (_r0 *TBox, _err error) {
	var _n_width int32
	if _n_width, _err = Int32Of(width, "TintboxScaleValue(width)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tintbox_scale_value(bbox._inner, C.int(_n_width))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TintboxShiftScaleValue wraps MEOS C function tintbox_shift_scale_value.
func TintboxShiftScaleValue(bbox *TBox, shift int, width int) (_r0 *TBox, _err error) {
	var _n_shift int32
	if _n_shift, _err = Int32Of(shift, "TintboxShiftScaleValue(shift)"); _err != nil {
		return
	}
	var _n_width int32
	if _n_width, _err = Int32Of(width, "TintboxShiftScaleValue(width)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tintbox_shift_scale_value(bbox._inner, C.int(_n_shift), C.int(_n_width))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TintboxShiftValue wraps MEOS C function tintbox_shift_value.
func TintboxShiftValue(bbox *TBox, shift int) (_r0 *TBox, _err error) {
	var _n_shift int32
	if _n_shift, _err = Int32Of(shift, "TintboxShiftValue(shift)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tintbox_shift_value(bbox._inner, C.int(_n_shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXScaleTime wraps MEOS C function tbox_scale_time.
func TBOXScaleTime(bbox *TBox, duration *Interval) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_scale_time(bbox._inner, duration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXShiftScaleTime wraps MEOS C function tbox_shift_scale_time.
func TBOXShiftScaleTime(bbox *TBox, shift *Interval, duration *Interval) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_shift_scale_time(bbox._inner, shift._inner, duration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXShiftTime wraps MEOS C function tbox_shift_time.
func TBOXShiftTime(bbox *TBox, shift *Interval) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_shift_time(bbox._inner, shift._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TbigintboxExpand wraps MEOS C function tbigintbox_expand.
func TbigintboxExpand(bbox *TBox, i int64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigintbox_expand(bbox._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TbigintboxScaleValue wraps MEOS C function tbigintbox_scale_value.
func TbigintboxScaleValue(bbox *TBox, width int64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigintbox_scale_value(bbox._inner, C.int64_t(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TbigintboxShiftScaleValue wraps MEOS C function tbigintbox_shift_scale_value.
func TbigintboxShiftScaleValue(bbox *TBox, shift int64, width int64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigintbox_shift_scale_value(bbox._inner, C.int64_t(shift), C.int64_t(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TbigintboxShiftValue wraps MEOS C function tbigintbox_shift_value.
func TbigintboxShiftValue(bbox *TBox, shift int64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigintbox_shift_value(bbox._inner, C.int64_t(shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// UnionTBOXTBOX wraps MEOS C function union_tbox_tbox.
func UnionTBOXTBOX(box1 *TBox, box2 *TBox, strict bool) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.gunion_tbox_tbox(box1._inner, box2._inner, C.bool(strict))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// IntersectionTBOXTBOX wraps MEOS C function intersection_tbox_tbox.
func IntersectionTBOXTBOX(box1 *TBox, box2 *TBox) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.intersection_tbox_tbox(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// AdjacentTBOXTBOX wraps MEOS C function adjacent_tbox_tbox.
func AdjacentTBOXTBOX(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_tbox_tbox(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTBOXTBOX wraps MEOS C function contained_tbox_tbox.
func ContainedTBOXTBOX(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_tbox_tbox(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsTBOXTBOX wraps MEOS C function contains_tbox_tbox.
func ContainsTBOXTBOX(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_tbox_tbox(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsTBOXTBOX wraps MEOS C function overlaps_tbox_tbox.
func OverlapsTBOXTBOX(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_tbox_tbox(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SameTBOXTBOX wraps MEOS C function same_tbox_tbox.
func SameTBOXTBOX(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.same_tbox_tbox(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterTBOXTBOX wraps MEOS C function after_tbox_tbox.
func AfterTBOXTBOX(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_tbox_tbox(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeTBOXTBOX wraps MEOS C function before_tbox_tbox.
func BeforeTBOXTBOX(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_tbox_tbox(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftTBOXTBOX wraps MEOS C function left_tbox_tbox.
func LeftTBOXTBOX(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_tbox_tbox(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterTBOXTBOX wraps MEOS C function overafter_tbox_tbox.
func OverafterTBOXTBOX(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_tbox_tbox(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeTBOXTBOX wraps MEOS C function overbefore_tbox_tbox.
func OverbeforeTBOXTBOX(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_tbox_tbox(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftTBOXTBOX wraps MEOS C function overleft_tbox_tbox.
func OverleftTBOXTBOX(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_tbox_tbox(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightTBOXTBOX wraps MEOS C function overright_tbox_tbox.
func OverrightTBOXTBOX(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_tbox_tbox(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightTBOXTBOX wraps MEOS C function right_tbox_tbox.
func RightTBOXTBOX(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_tbox_tbox(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentNumspanTBOX wraps MEOS C function adjacent_numspan_tbox.
func AdjacentNumspanTBOX(s *Span, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_numspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentTBOXNumspan wraps MEOS C function adjacent_tbox_numspan.
func AdjacentTBOXNumspan(bbox *TBox, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_tbox_numspan(bbox._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentTBOXTstzspan wraps MEOS C function adjacent_tbox_tstzspan.
func AdjacentTBOXTstzspan(bbox *TBox, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_tbox_tstzspan(bbox._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentTstzspanTBOX wraps MEOS C function adjacent_tstzspan_tbox.
func AdjacentTstzspanTBOX(s *Span, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_tstzspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedNumspanTBOX wraps MEOS C function contained_numspan_tbox.
func ContainedNumspanTBOX(s *Span, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_numspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTBOXNumspan wraps MEOS C function contained_tbox_numspan.
func ContainedTBOXNumspan(bbox *TBox, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_tbox_numspan(bbox._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTBOXTstzspan wraps MEOS C function contained_tbox_tstzspan.
func ContainedTBOXTstzspan(bbox *TBox, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_tbox_tstzspan(bbox._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTstzspanTBOX wraps MEOS C function contained_tstzspan_tbox.
func ContainedTstzspanTBOX(s *Span, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_tstzspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsNumspanTBOX wraps MEOS C function contains_numspan_tbox.
func ContainsNumspanTBOX(s *Span, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_numspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsTBOXNumspan wraps MEOS C function contains_tbox_numspan.
func ContainsTBOXNumspan(bbox *TBox, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_tbox_numspan(bbox._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsTBOXTstzspan wraps MEOS C function contains_tbox_tstzspan.
func ContainsTBOXTstzspan(bbox *TBox, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_tbox_tstzspan(bbox._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsTstzspanTBOX wraps MEOS C function contains_tstzspan_tbox.
func ContainsTstzspanTBOX(s *Span, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_tstzspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsNumspanTBOX wraps MEOS C function overlaps_numspan_tbox.
func OverlapsNumspanTBOX(s *Span, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_numspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsTBOXNumspan wraps MEOS C function overlaps_tbox_numspan.
func OverlapsTBOXNumspan(bbox *TBox, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_tbox_numspan(bbox._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsTBOXTstzspan wraps MEOS C function overlaps_tbox_tstzspan.
func OverlapsTBOXTstzspan(bbox *TBox, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_tbox_tstzspan(bbox._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsTstzspanTBOX wraps MEOS C function overlaps_tstzspan_tbox.
func OverlapsTstzspanTBOX(s *Span, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_tstzspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SameNumspanTBOX wraps MEOS C function same_numspan_tbox.
func SameNumspanTBOX(s *Span, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.same_numspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SameTBOXNumspan wraps MEOS C function same_tbox_numspan.
func SameTBOXNumspan(bbox *TBox, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.same_tbox_numspan(bbox._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SameTBOXTstzspan wraps MEOS C function same_tbox_tstzspan.
func SameTBOXTstzspan(bbox *TBox, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.same_tbox_tstzspan(bbox._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SameTstzspanTBOX wraps MEOS C function same_tstzspan_tbox.
func SameTstzspanTBOX(s *Span, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.same_tstzspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterTBOXTstzspan wraps MEOS C function after_tbox_tstzspan.
func AfterTBOXTstzspan(bbox *TBox, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_tbox_tstzspan(bbox._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterTstzspanTBOX wraps MEOS C function after_tstzspan_tbox.
func AfterTstzspanTBOX(s *Span, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_tstzspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeTBOXTstzspan wraps MEOS C function before_tbox_tstzspan.
func BeforeTBOXTstzspan(bbox *TBox, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_tbox_tstzspan(bbox._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeTstzspanTBOX wraps MEOS C function before_tstzspan_tbox.
func BeforeTstzspanTBOX(s *Span, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_tstzspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftNumspanTBOX wraps MEOS C function left_numspan_tbox.
func LeftNumspanTBOX(s *Span, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_numspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftTBOXNumspan wraps MEOS C function left_tbox_numspan.
func LeftTBOXNumspan(bbox *TBox, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_tbox_numspan(bbox._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterTBOXTstzspan wraps MEOS C function overafter_tbox_tstzspan.
func OverafterTBOXTstzspan(bbox *TBox, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_tbox_tstzspan(bbox._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterTstzspanTBOX wraps MEOS C function overafter_tstzspan_tbox.
func OverafterTstzspanTBOX(s *Span, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_tstzspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeTBOXTstzspan wraps MEOS C function overbefore_tbox_tstzspan.
func OverbeforeTBOXTstzspan(bbox *TBox, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_tbox_tstzspan(bbox._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeTstzspanTBOX wraps MEOS C function overbefore_tstzspan_tbox.
func OverbeforeTstzspanTBOX(s *Span, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_tstzspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftNumspanTBOX wraps MEOS C function overleft_numspan_tbox.
func OverleftNumspanTBOX(s *Span, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_numspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftTBOXNumspan wraps MEOS C function overleft_tbox_numspan.
func OverleftTBOXNumspan(bbox *TBox, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_tbox_numspan(bbox._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightNumspanTBOX wraps MEOS C function overright_numspan_tbox.
func OverrightNumspanTBOX(s *Span, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_numspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightTBOXNumspan wraps MEOS C function overright_tbox_numspan.
func OverrightTBOXNumspan(bbox *TBox, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_tbox_numspan(bbox._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightNumspanTBOX wraps MEOS C function right_numspan_tbox.
func RightNumspanTBOX(s *Span, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_numspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightTBOXNumspan wraps MEOS C function right_tbox_numspan.
func RightTBOXNumspan(bbox *TBox, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_tbox_numspan(bbox._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentTBOXTstzspanset wraps MEOS C function adjacent_tbox_tstzspanset.
func AdjacentTBOXTstzspanset(bbox *TBox, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_tbox_tstzspanset(bbox._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentTstzspansetTBOX wraps MEOS C function adjacent_tstzspanset_tbox.
func AdjacentTstzspansetTBOX(ss *SpanSet, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_tstzspanset_tbox(ss._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTBOXTstzspanset wraps MEOS C function contained_tbox_tstzspanset.
func ContainedTBOXTstzspanset(bbox *TBox, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_tbox_tstzspanset(bbox._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTstzspansetTBOX wraps MEOS C function contained_tstzspanset_tbox.
func ContainedTstzspansetTBOX(ss *SpanSet, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_tstzspanset_tbox(ss._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsTBOXTstzspanset wraps MEOS C function contains_tbox_tstzspanset.
func ContainsTBOXTstzspanset(bbox *TBox, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_tbox_tstzspanset(bbox._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsTstzspansetTBOX wraps MEOS C function contains_tstzspanset_tbox.
func ContainsTstzspansetTBOX(ss *SpanSet, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_tstzspanset_tbox(ss._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsTBOXTstzspanset wraps MEOS C function overlaps_tbox_tstzspanset.
func OverlapsTBOXTstzspanset(bbox *TBox, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_tbox_tstzspanset(bbox._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsTstzspansetTBOX wraps MEOS C function overlaps_tstzspanset_tbox.
func OverlapsTstzspansetTBOX(ss *SpanSet, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_tstzspanset_tbox(ss._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SameTBOXTstzspanset wraps MEOS C function same_tbox_tstzspanset.
func SameTBOXTstzspanset(bbox *TBox, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.same_tbox_tstzspanset(bbox._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SameTstzspansetTBOX wraps MEOS C function same_tstzspanset_tbox.
func SameTstzspansetTBOX(ss *SpanSet, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.same_tstzspanset_tbox(ss._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterTBOXTstzspanset wraps MEOS C function after_tbox_tstzspanset.
func AfterTBOXTstzspanset(bbox *TBox, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_tbox_tstzspanset(bbox._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterTstzspansetTBOX wraps MEOS C function after_tstzspanset_tbox.
func AfterTstzspansetTBOX(ss *SpanSet, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_tstzspanset_tbox(ss._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeTBOXTstzspanset wraps MEOS C function before_tbox_tstzspanset.
func BeforeTBOXTstzspanset(bbox *TBox, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_tbox_tstzspanset(bbox._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeTstzspansetTBOX wraps MEOS C function before_tstzspanset_tbox.
func BeforeTstzspansetTBOX(ss *SpanSet, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_tstzspanset_tbox(ss._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterTBOXTstzspanset wraps MEOS C function overafter_tbox_tstzspanset.
func OverafterTBOXTstzspanset(bbox *TBox, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_tbox_tstzspanset(bbox._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterTstzspansetTBOX wraps MEOS C function overafter_tstzspanset_tbox.
func OverafterTstzspansetTBOX(ss *SpanSet, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_tstzspanset_tbox(ss._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeTBOXTstzspanset wraps MEOS C function overbefore_tbox_tstzspanset.
func OverbeforeTBOXTstzspanset(bbox *TBox, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_tbox_tstzspanset(bbox._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeTstzspansetTBOX wraps MEOS C function overbefore_tstzspanset_tbox.
func OverbeforeTstzspansetTBOX(ss *SpanSet, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_tstzspanset_tbox(ss._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXCmp wraps MEOS C function tbox_cmp.
func TBOXCmp(box1 *TBox, box2 *TBox) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_cmp(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// TBOXEq wraps MEOS C function tbox_eq.
func TBOXEq(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_eq(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXGe wraps MEOS C function tbox_ge.
func TBOXGe(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_ge(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXGt wraps MEOS C function tbox_gt.
func TBOXGt(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_gt(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXLe wraps MEOS C function tbox_le.
func TBOXLe(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_le(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXLt wraps MEOS C function tbox_lt.
func TBOXLt(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_lt(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXNe wraps MEOS C function tbox_ne.
func TBOXNe(box1 *TBox, box2 *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_ne(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TBOXSortkey wraps MEOS C function tbox_sortkey.
func TBOXSortkey(bbox *TBox, size unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_sortkey(bbox._inner, (*C.size_t)(unsafe.Pointer(size)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TboolFromMFJSON wraps MEOS C function tbool_from_mfjson.
func TboolFromMFJSON(str string) (_r0 *Temporal, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tbool_from_mfjson(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TboolIn wraps MEOS C function tbool_in.
func TboolIn(str string) (_r0 *Temporal, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tbool_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalAsHexwkb wraps MEOS C function temporal_as_hexwkb.
func TemporalAsHexwkb(temp *Temporal, variant uint8) (_r0 string, _err error) {
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.temporal_as_hexwkb(temp._inner, C.uint8_t(variant), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// TemporalAsMFJSON wraps MEOS C function temporal_as_mfjson.
func TemporalAsMFJSON(temp *Temporal, option int, flags int, maxdd int, srs *string) (_r0 string, _err error) {
	var _n_option int32
	if _n_option, _err = Int32Of(option, "TemporalAsMFJSON(option)"); _err != nil {
		return
	}
	var _n_flags int32
	if _n_flags, _err = Int32Of(flags, "TemporalAsMFJSON(flags)"); _err != nil {
		return
	}
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "TemporalAsMFJSON(maxdd)"); _err != nil {
		return
	}
	var _c_srs *C.char
	if srs != nil {
		_c_srs = C.CString(*srs)
		defer C.free(unsafe.Pointer(_c_srs))
	}
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.temporal_as_mfjson(temp._inner, C.int(_n_option), C.int(_n_flags), C.int(_n_maxdd), _c_srs, &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// TemporalAsWKB wraps MEOS C function temporal_as_wkb.
func TemporalAsWKB(temp *Temporal, variant uint8, size_out unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_as_wkb(temp._inner, C.uint8_t(variant), (*C.size_t)(unsafe.Pointer(size_out)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// WKBVariantFromEndian wraps MEOS C function wkb_variant_from_endian.
func WKBVariantFromEndian(endian *string) (_r0 uint8, _err error) {
	var _c_endian *C.char
	if endian != nil {
		_c_endian = C.CString(*endian)
		defer C.free(unsafe.Pointer(_c_endian))
	}
	C.meos_errno_reset()
	_cret := C.wkb_variant_from_endian(_c_endian)
	if _err = meosError(); _err != nil {
		return
	}
	return uint8(_cret), nil
}

// InterptypeName wraps MEOS C function interptype_name.
func InterptypeName(interp InterpType) (_r0 string, _err error) {
	C.meos_errno_reset()
	_cret := C.interptype_name(C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return C.GoString(_cret), nil
}

// InterptypeFromString wraps MEOS C function interptype_from_string.
func InterptypeFromString(str string) (_r0 InterpType, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.interptype_from_string(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return InterpType(_cret), nil
}

// TempsubtypeName wraps MEOS C function tempsubtype_name.
func TempsubtypeName(subtype TempSubtype) (_r0 string, _err error) {
	C.meos_errno_reset()
	_cret := C.tempsubtype_name(C.tempSubtype(subtype))
	if _err = meosError(); _err != nil {
		return
	}
	return C.GoString(_cret), nil
}

// TempsubtypeFromString wraps MEOS C function tempsubtype_from_string.
func TempsubtypeFromString(str string) (_r0 TempSubtype, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tempsubtype_from_string(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return TempSubtype(_cret), nil
}

// TemporalFromHexwkb wraps MEOS C function temporal_from_hexwkb.
func TemporalFromHexwkb(hexwkb string) (_r0 *Temporal, _err error) {
	_c_hexwkb := C.CString(hexwkb)
	defer C.free(unsafe.Pointer(_c_hexwkb))
	C.meos_errno_reset()
	_cret := C.temporal_from_hexwkb(_c_hexwkb)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalFromWKB wraps MEOS C function temporal_from_wkb.
func TemporalFromWKB(wkb unsafe.Pointer, size uint) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_from_wkb((*C.uint8_t)(unsafe.Pointer(wkb)), C.size_t(size))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalOut wraps MEOS C function temporal_out.
func TemporalOut(temp *Temporal, maxdd int) (_r0 string, _err error) {
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "TemporalOut(maxdd)"); _err != nil {
		return
	}
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.temporal_out(temp._inner, C.int(_n_maxdd), &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// TemparrOut wraps MEOS C function temparr_out.
func TemparrOut(temparr unsafe.Pointer, count int, maxdd int) (_r0 unsafe.Pointer, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TemparrOut(count)"); _err != nil {
		return
	}
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "TemparrOut(maxdd)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.temparr_out((**C.Temporal)(unsafe.Pointer(temparr)), C.int(_n_count), C.int(_n_maxdd))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TfloatFromMFJSON wraps MEOS C function tfloat_from_mfjson.
func TfloatFromMFJSON(str string) (_r0 *Temporal, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tfloat_from_mfjson(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatIn wraps MEOS C function tfloat_in.
func TfloatIn(str string) (_r0 *Temporal, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tfloat_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TintFromMFJSON wraps MEOS C function tint_from_mfjson.
func TintFromMFJSON(str string) (_r0 *Temporal, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tint_from_mfjson(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TbigintFromMFJSON wraps MEOS C function tbigint_from_mfjson.
func TbigintFromMFJSON(str string) (_r0 *Temporal, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tbigint_from_mfjson(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TintIn wraps MEOS C function tint_in.
func TintIn(str string) (_r0 *Temporal, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tint_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TbigintIn wraps MEOS C function tbigint_in.
func TbigintIn(str string) (_r0 *Temporal, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tbigint_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TtextFromMFJSON wraps MEOS C function ttext_from_mfjson.
func TtextFromMFJSON(str string) (_r0 *Temporal, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.ttext_from_mfjson(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TtextIn wraps MEOS C function ttext_in.
func TtextIn(str string) (_r0 *Temporal, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.ttext_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TboolFromBaseTemp wraps MEOS C function tbool_from_base_temp.
func TboolFromBaseTemp(b bool, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tbool_from_base_temp(C.bool(b), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TboolinstMake wraps MEOS C function tboolinst_make.
func TboolinstMake(b bool, t int64) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tboolinst_make(C.bool(b), C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TboolseqFromBaseTstzset wraps MEOS C function tboolseq_from_base_tstzset.
func TboolseqFromBaseTstzset(b bool, s *Set) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tboolseq_from_base_tstzset(C.bool(b), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TboolseqFromBaseTstzspan wraps MEOS C function tboolseq_from_base_tstzspan.
func TboolseqFromBaseTstzspan(b bool, s *Span) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tboolseq_from_base_tstzspan(C.bool(b), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TboolseqsetFromBaseTstzspanset wraps MEOS C function tboolseqset_from_base_tstzspanset.
func TboolseqsetFromBaseTstzspanset(b bool, ss *SpanSet) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tboolseqset_from_base_tstzspanset(C.bool(b), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TemporalCopy wraps MEOS C function temporal_copy.
func TemporalCopy(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_copy(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatFromBaseTemp wraps MEOS C function tfloat_from_base_temp.
func TfloatFromBaseTemp(d float64, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_from_base_temp(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatinstMake wraps MEOS C function tfloatinst_make.
func TfloatinstMake(d float64, t int64) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloatinst_make(C.double(d), C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TfloatseqFromBaseTstzset wraps MEOS C function tfloatseq_from_base_tstzset.
func TfloatseqFromBaseTstzset(d float64, s *Set) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloatseq_from_base_tstzset(C.double(d), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TfloatseqFromBaseTstzspan wraps MEOS C function tfloatseq_from_base_tstzspan.
func TfloatseqFromBaseTstzspan(d float64, s *Span, interp InterpType) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloatseq_from_base_tstzspan(C.double(d), s._inner, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TfloatseqsetFromBaseTstzspanset wraps MEOS C function tfloatseqset_from_base_tstzspanset.
func TfloatseqsetFromBaseTstzspanset(d float64, ss *SpanSet, interp InterpType) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloatseqset_from_base_tstzspanset(C.double(d), ss._inner, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TintFromBaseTemp wraps MEOS C function tint_from_base_temp.
func TintFromBaseTemp(i int32, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_from_base_temp(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TbigintFromBaseTemp wraps MEOS C function tbigint_from_base_temp.
func TbigintFromBaseTemp(i int64, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_from_base_temp(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TintinstMake wraps MEOS C function tintinst_make.
func TintinstMake(i int, t int64) (_r0 *TInstant, _err error) {
	var _n_i int32
	if _n_i, _err = Int32Of(i, "TintinstMake(i)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tintinst_make(C.int(_n_i), C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TbigintinstMake wraps MEOS C function tbigintinst_make.
func TbigintinstMake(i int64, t int64) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigintinst_make(C.int64_t(i), C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TintseqFromBaseTstzset wraps MEOS C function tintseq_from_base_tstzset.
func TintseqFromBaseTstzset(i int, s *Set) (_r0 *TSequence, _err error) {
	var _n_i int32
	if _n_i, _err = Int32Of(i, "TintseqFromBaseTstzset(i)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tintseq_from_base_tstzset(C.int(_n_i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TbigintseqFromBaseTstzset wraps MEOS C function tbigintseq_from_base_tstzset.
func TbigintseqFromBaseTstzset(i int64, s *Set) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigintseq_from_base_tstzset(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TintseqFromBaseTstzspan wraps MEOS C function tintseq_from_base_tstzspan.
func TintseqFromBaseTstzspan(i int, s *Span) (_r0 *TSequence, _err error) {
	var _n_i int32
	if _n_i, _err = Int32Of(i, "TintseqFromBaseTstzspan(i)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tintseq_from_base_tstzspan(C.int(_n_i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TbigintseqFromBaseTstzspan wraps MEOS C function tbigintseq_from_base_tstzspan.
func TbigintseqFromBaseTstzspan(i int64, s *Span) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigintseq_from_base_tstzspan(C.int64_t(i), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TintseqsetFromBaseTstzspanset wraps MEOS C function tintseqset_from_base_tstzspanset.
func TintseqsetFromBaseTstzspanset(i int, ss *SpanSet) (_r0 *TSequenceSet, _err error) {
	var _n_i int32
	if _n_i, _err = Int32Of(i, "TintseqsetFromBaseTstzspanset(i)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tintseqset_from_base_tstzspanset(C.int(_n_i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TbigintseqsetFromBaseTstzspanset wraps MEOS C function tbigintseqset_from_base_tstzspanset.
func TbigintseqsetFromBaseTstzspanset(i int64, ss *SpanSet) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigintseqset_from_base_tstzspanset(C.int64_t(i), ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequenceMake wraps MEOS C function tsequence_make.
func TsequenceMake(instants unsafe.Pointer, count int, lower_inc bool, upper_inc bool, interp InterpType, normalize bool) (_r0 *TSequence, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TsequenceMake(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tsequence_make((**C.TInstant)(unsafe.Pointer(instants)), C.int(_n_count), C.bool(lower_inc), C.bool(upper_inc), C.interpType(interp), C.bool(normalize))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TsequencesetMake wraps MEOS C function tsequenceset_make.
func TsequencesetMake(sequences unsafe.Pointer, count int, normalize bool) (_r0 *TSequenceSet, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TsequencesetMake(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tsequenceset_make((**C.TSequence)(unsafe.Pointer(sequences)), C.int(_n_count), C.bool(normalize))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TsequencesetMakeGaps wraps MEOS C function tsequenceset_make_gaps.
func TsequencesetMakeGaps(instants unsafe.Pointer, count int, interp InterpType, maxt *Interval, maxdist float64) (_r0 *TSequenceSet, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TsequencesetMakeGaps(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tsequenceset_make_gaps((**C.TInstant)(unsafe.Pointer(instants)), C.int(_n_count), C.interpType(interp), maxt.Inner(), C.double(maxdist))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TtextFromBaseTemp wraps MEOS C function ttext_from_base_temp.
func TtextFromBaseTemp(txt string, temp *Temporal) (_r0 *Temporal, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ttext_from_base_temp(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TtextinstMake wraps MEOS C function ttextinst_make.
func TtextinstMake(txt string, t int64) (_r0 *TInstant, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ttextinst_make(_c_txt, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TtextseqFromBaseTstzset wraps MEOS C function ttextseq_from_base_tstzset.
func TtextseqFromBaseTstzset(txt string, s *Set) (_r0 *TSequence, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ttextseq_from_base_tstzset(_c_txt, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TtextseqFromBaseTstzspan wraps MEOS C function ttextseq_from_base_tstzspan.
func TtextseqFromBaseTstzspan(txt string, s *Span) (_r0 *TSequence, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ttextseq_from_base_tstzspan(_c_txt, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TtextseqsetFromBaseTstzspanset wraps MEOS C function ttextseqset_from_base_tstzspanset.
func TtextseqsetFromBaseTstzspanset(txt string, ss *SpanSet) (_r0 *TSequenceSet, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ttextseqset_from_base_tstzspanset(_c_txt, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TboolToTint wraps MEOS C function tbool_to_tint.
func TboolToTint(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tbool_to_tint(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalToTstzspan wraps MEOS C function temporal_to_tstzspan.
func TemporalToTstzspan(temp *Temporal) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_to_tstzspan(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TfloatToTint wraps MEOS C function tfloat_to_tint.
func TfloatToTint(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_to_tint(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatToTbigint wraps MEOS C function tfloat_to_tbigint.
func TfloatToTbigint(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_to_tbigint(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TintToTfloat wraps MEOS C function tint_to_tfloat.
func TintToTfloat(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_to_tfloat(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TintToTbigint wraps MEOS C function tint_to_tbigint.
func TintToTbigint(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_to_tbigint(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TbigintToTint wraps MEOS C function tbigint_to_tint.
func TbigintToTint(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_to_tint(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TbigintToTfloat wraps MEOS C function tbigint_to_tfloat.
func TbigintToTfloat(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_to_tfloat(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TnumberToSpan wraps MEOS C function tnumber_to_span.
func TnumberToSpan(temp *Temporal) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_to_span(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TnumberToTBOX wraps MEOS C function tnumber_to_tbox.
func TnumberToTBOX(temp *Temporal) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_to_tbox(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TboolEndValue wraps MEOS C function tbool_end_value.
func TboolEndValue(temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbool_end_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TboolStartValue wraps MEOS C function tbool_start_value.
func TboolStartValue(temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbool_start_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TboolValue wraps MEOS C function tbool_value.
func TboolValue(temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tbool_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TboolValueAtTimestamptz wraps MEOS C function tbool_value_at_timestamptz.
func TboolValueAtTimestamptz(temp *Temporal, t int64, strict bool) (_r0 bool, _r1 bool, _err error) {
	var _out_value C.bool
	C.meos_errno_reset()
	_cret := C.tbool_value_at_timestamptz(temp._inner, C.TimestampTz(t), C.bool(strict), &_out_value)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), bool(_out_value), nil
}

// TboolValueN wraps MEOS C function tbool_value_n.
func TboolValueN(temp *Temporal, n int) (_r0 bool, _r1 bool, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "TboolValueN(n)"); _err != nil {
		return
	}
	var _out_result C.bool
	C.meos_errno_reset()
	_cret := C.tbool_value_n(temp._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), bool(_out_result), nil
}

// TboolValues wraps MEOS C function tbool_values.
func TboolValues(temp *Temporal, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tbool_values(temp._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TboolUnnest wraps MEOS C function tbool_unnest.
func TboolUnnest(temp *Temporal, values unsafe.Pointer, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tbool_unnest(temp._inner, (**C.bool)(unsafe.Pointer(values)), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TemporalDuration wraps MEOS C function temporal_duration.
func TemporalDuration(temp *Temporal, boundspan bool) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_duration(temp._inner, C.bool(boundspan))
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// TemporalEndInstant wraps MEOS C function temporal_end_instant.
func TemporalEndInstant(temp *Temporal) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_end_instant(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TemporalEndSequence wraps MEOS C function temporal_end_sequence.
func TemporalEndSequence(temp *Temporal) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_end_sequence(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TemporalEndTimestamptz wraps MEOS C function temporal_end_timestamptz.
func TemporalEndTimestamptz(temp *Temporal) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_end_timestamptz(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TemporalHash wraps MEOS C function temporal_hash.
func TemporalHash(temp *Temporal) (_r0 uint32, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_hash(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return uint32(_cret), nil
}

// TemporalHashExtended wraps MEOS C function temporal_hash_extended.
func TemporalHashExtended(temp *Temporal, seed uint64) (_r0 uint64, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_hash_extended(temp._inner, C.uint64_t(seed))
	if _err = meosError(); _err != nil {
		return
	}
	return uint64(_cret), nil
}

// TemporalInstantN wraps MEOS C function temporal_instant_n.
func TemporalInstantN(temp *Temporal, n int) (_r0 *TInstant, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "TemporalInstantN(n)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.temporal_instant_n(temp._inner, C.int(_n_n))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TemporalInstants wraps MEOS C function temporal_instants.
func TemporalInstants(temp *Temporal, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_instants(temp._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TemporalInterp wraps MEOS C function temporal_interp.
func TemporalInterp(temp *Temporal) (_r0 string, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_interp(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return C.GoString(_cret), nil
}

// TemporalLowerInc wraps MEOS C function temporal_lower_inc.
func TemporalLowerInc(temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_lower_inc(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TemporalMaxInstant wraps MEOS C function temporal_max_instant.
func TemporalMaxInstant(temp *Temporal) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_max_instant(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TemporalMemSize wraps MEOS C function temporal_mem_size.
func TemporalMemSize(temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_mem_size(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// TemporalMinInstant wraps MEOS C function temporal_min_instant.
func TemporalMinInstant(temp *Temporal) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_min_instant(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TemporalNumInstants wraps MEOS C function temporal_num_instants.
func TemporalNumInstants(temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_num_instants(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// TemporalNumSequences wraps MEOS C function temporal_num_sequences.
func TemporalNumSequences(temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_num_sequences(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// TemporalNumTimestamps wraps MEOS C function temporal_num_timestamps.
func TemporalNumTimestamps(temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_num_timestamps(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// TemporalSegmentMaxDuration wraps MEOS C function temporal_segment_max_duration.
func TemporalSegmentMaxDuration(temp *Temporal, duration *Interval, strict bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_segment_max_duration(temp._inner, duration._inner, C.bool(strict))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TemporalSegmentMinDuration wraps MEOS C function temporal_segment_min_duration.
func TemporalSegmentMinDuration(temp *Temporal, duration *Interval, strict bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_segment_min_duration(temp._inner, duration._inner, C.bool(strict))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TemporalSegments wraps MEOS C function temporal_segments.
func TemporalSegments(temp *Temporal, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_segments(temp._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TemporalSequenceN wraps MEOS C function temporal_sequence_n.
func TemporalSequenceN(temp *Temporal, i int) (_r0 *TSequence, _err error) {
	var _n_i int32
	if _n_i, _err = Int32Of(i, "TemporalSequenceN(i)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.temporal_sequence_n(temp._inner, C.int(_n_i))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TemporalSequences wraps MEOS C function temporal_sequences.
func TemporalSequences(temp *Temporal, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_sequences(temp._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TemporalStartInstant wraps MEOS C function temporal_start_instant.
func TemporalStartInstant(temp *Temporal) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_start_instant(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TemporalStartSequence wraps MEOS C function temporal_start_sequence.
func TemporalStartSequence(temp *Temporal) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_start_sequence(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TemporalStartTimestamptz wraps MEOS C function temporal_start_timestamptz.
func TemporalStartTimestamptz(temp *Temporal) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_start_timestamptz(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TemporalStops wraps MEOS C function temporal_stops.
func TemporalStops(temp *Temporal, maxdist float64, minduration *Interval) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_stops(temp._inner, C.double(maxdist), minduration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TemporalSubtype wraps MEOS C function temporal_subtype.
func TemporalSubtype(temp *Temporal) (_r0 string, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_subtype(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return C.GoString(_cret), nil
}

// TemporalBasetypeName wraps MEOS C function temporal_basetype_name.
func TemporalBasetypeName(temp *Temporal) (_r0 string, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_basetype_name(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return C.GoString(_cret), nil
}

// TemporalTime wraps MEOS C function temporal_time.
func TemporalTime(temp *Temporal) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_time(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// TemporalTimestamps wraps MEOS C function temporal_timestamps.
func TemporalTimestamps(temp *Temporal, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_timestamps(temp._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TemporalTimestamptzN wraps MEOS C function temporal_timestamptz_n.
func TemporalTimestamptzN(temp *Temporal, n int) (_r0 bool, _r1 int64, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "TemporalTimestamptzN(n)"); _err != nil {
		return
	}
	var _out_result C.TimestampTz
	C.meos_errno_reset()
	_cret := C.temporal_timestamptz_n(temp._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int64(_out_result), nil
}

// TemporalUpperInc wraps MEOS C function temporal_upper_inc.
func TemporalUpperInc(temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_upper_inc(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TemporalValueset wraps MEOS C function temporal_valueset.
func TemporalValueset(temp *Temporal) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_valueset(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TfloatEndValue wraps MEOS C function tfloat_end_value.
func TfloatEndValue(temp *Temporal) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_end_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TfloatMinValue wraps MEOS C function tfloat_min_value.
func TfloatMinValue(temp *Temporal) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_min_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TfloatMaxValue wraps MEOS C function tfloat_max_value.
func TfloatMaxValue(temp *Temporal) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_max_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TfloatStartValue wraps MEOS C function tfloat_start_value.
func TfloatStartValue(temp *Temporal) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_start_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TfloatValue wraps MEOS C function tfloat_value.
func TfloatValue(temp *Temporal) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TfloatValueAtTimestamptz wraps MEOS C function tfloat_value_at_timestamptz.
func TfloatValueAtTimestamptz(temp *Temporal, t int64, strict bool) (_r0 bool, _r1 float64, _err error) {
	var _out_value C.double
	C.meos_errno_reset()
	_cret := C.tfloat_value_at_timestamptz(temp._inner, C.TimestampTz(t), C.bool(strict), &_out_value)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), float64(_out_value), nil
}

// TfloatValueN wraps MEOS C function tfloat_value_n.
func TfloatValueN(temp *Temporal, n int) (_r0 bool, _r1 float64, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "TfloatValueN(n)"); _err != nil {
		return
	}
	var _out_result C.double
	C.meos_errno_reset()
	_cret := C.tfloat_value_n(temp._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), float64(_out_result), nil
}

// TfloatValues wraps MEOS C function tfloat_values.
func TfloatValues(temp *Temporal, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_values(temp._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TfloatUnnest wraps MEOS C function tfloat_unnest.
func TfloatUnnest(temp *Temporal, values unsafe.Pointer, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_unnest(temp._inner, (**C.double)(unsafe.Pointer(values)), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TinstantTimestamptz wraps MEOS C function tinstant_timestamptz.
func TinstantTimestamptz(inst *TInstant) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.tinstant_timestamptz(inst._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TintEndValue wraps MEOS C function tint_end_value.
func TintEndValue(temp *Temporal) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_end_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// TbigintEndValue wraps MEOS C function tbigint_end_value.
func TbigintEndValue(temp *Temporal) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_end_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TintMaxValue wraps MEOS C function tint_max_value.
func TintMaxValue(temp *Temporal) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_max_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// TbigintMaxValue wraps MEOS C function tbigint_max_value.
func TbigintMaxValue(temp *Temporal) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_max_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TintMinValue wraps MEOS C function tint_min_value.
func TintMinValue(temp *Temporal) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_min_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// TbigintMinValue wraps MEOS C function tbigint_min_value.
func TbigintMinValue(temp *Temporal) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_min_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TintStartValue wraps MEOS C function tint_start_value.
func TintStartValue(temp *Temporal) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_start_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// TbigintStartValue wraps MEOS C function tbigint_start_value.
func TbigintStartValue(temp *Temporal) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_start_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TintValue wraps MEOS C function tint_value.
func TintValue(temp *Temporal) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// TbigintValue wraps MEOS C function tbigint_value.
func TbigintValue(temp *Temporal) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// TbigintValueAtTimestamptz wraps MEOS C function tbigint_value_at_timestamptz.
func TbigintValueAtTimestamptz(temp *Temporal, t int64, strict bool) (_r0 bool, _r1 int64, _err error) {
	var _out_value C.int64_t
	C.meos_errno_reset()
	_cret := C.tbigint_value_at_timestamptz(temp._inner, C.TimestampTz(t), C.bool(strict), &_out_value)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int64(_out_value), nil
}

// TintValueAtTimestamptz wraps MEOS C function tint_value_at_timestamptz.
func TintValueAtTimestamptz(temp *Temporal, t int64, strict bool) (_r0 bool, _r1 int32, _err error) {
	var _out_value C.int32_t
	C.meos_errno_reset()
	_cret := C.tint_value_at_timestamptz(temp._inner, C.TimestampTz(t), C.bool(strict), &_out_value)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int32(_out_value), nil
}

// TintValueN wraps MEOS C function tint_value_n.
func TintValueN(temp *Temporal, n int) (_r0 bool, _r1 int32, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "TintValueN(n)"); _err != nil {
		return
	}
	var _out_result C.int32_t
	C.meos_errno_reset()
	_cret := C.tint_value_n(temp._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int32(_out_result), nil
}

// TbigintValueN wraps MEOS C function tbigint_value_n.
func TbigintValueN(temp *Temporal, n int) (_r0 bool, _r1 int64, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "TbigintValueN(n)"); _err != nil {
		return
	}
	var _out_result C.int64_t
	C.meos_errno_reset()
	_cret := C.tbigint_value_n(temp._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), int64(_out_result), nil
}

// TintValues wraps MEOS C function tint_values.
func TintValues(temp *Temporal, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_values(temp._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TintUnnest wraps MEOS C function tint_unnest.
func TintUnnest(temp *Temporal, values unsafe.Pointer, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_unnest(temp._inner, (**C.int32_t)(unsafe.Pointer(values)), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TbigintValues wraps MEOS C function tbigint_values.
func TbigintValues(temp *Temporal, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_values(temp._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TbigintUnnest wraps MEOS C function tbigint_unnest.
func TbigintUnnest(temp *Temporal, values unsafe.Pointer, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_unnest(temp._inner, (**C.int64_t)(unsafe.Pointer(values)), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TnumberAvgValue wraps MEOS C function tnumber_avg_value.
func TnumberAvgValue(temp *Temporal) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_avg_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TnumberIntegral wraps MEOS C function tnumber_integral.
func TnumberIntegral(temp *Temporal) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_integral(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TnumberTwavg wraps MEOS C function tnumber_twavg.
func TnumberTwavg(temp *Temporal) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_twavg(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TnumberValuespans wraps MEOS C function tnumber_valuespans.
func TnumberValuespans(temp *Temporal) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_valuespans(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// TtextEndValue wraps MEOS C function ttext_end_value.
func TtextEndValue(temp *Temporal) (_r0 string, _err error) {
	C.meos_errno_reset()
	_cret := C.ttext_end_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return goText(_cret), nil
}

// TtextMaxValue wraps MEOS C function ttext_max_value.
func TtextMaxValue(temp *Temporal) (_r0 string, _err error) {
	C.meos_errno_reset()
	_cret := C.ttext_max_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return goText(_cret), nil
}

// TtextMinValue wraps MEOS C function ttext_min_value.
func TtextMinValue(temp *Temporal) (_r0 string, _err error) {
	C.meos_errno_reset()
	_cret := C.ttext_min_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return goText(_cret), nil
}

// TtextStartValue wraps MEOS C function ttext_start_value.
func TtextStartValue(temp *Temporal) (_r0 string, _err error) {
	C.meos_errno_reset()
	_cret := C.ttext_start_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return goText(_cret), nil
}

// TtextValue wraps MEOS C function ttext_value.
func TtextValue(temp *Temporal) (_r0 string, _err error) {
	C.meos_errno_reset()
	_cret := C.ttext_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return goText(_cret), nil
}

// TtextValueAtTimestamptz wraps MEOS C function ttext_value_at_timestamptz.
func TtextValueAtTimestamptz(temp *Temporal, t int64, strict bool) (_r0 bool, _r1 string, _err error) {
	var _out_value *C.text
	C.meos_errno_reset()
	_cret := C.ttext_value_at_timestamptz(temp._inner, C.TimestampTz(t), C.bool(strict), &_out_value)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), goText(_out_value), nil
}

// TtextValueN wraps MEOS C function ttext_value_n.
func TtextValueN(temp *Temporal, n int) (_r0 bool, _r1 string, _err error) {
	var _n_n int32
	if _n_n, _err = Int32Of(n, "TtextValueN(n)"); _err != nil {
		return
	}
	var _out_result *C.text
	C.meos_errno_reset()
	_cret := C.ttext_value_n(temp._inner, C.int(_n_n), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), goText(_out_result), nil
}

// TtextValues wraps MEOS C function ttext_values.
func TtextValues(temp *Temporal, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.ttext_values(temp._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TtextUnnest wraps MEOS C function ttext_unnest.
func TtextUnnest(temp *Temporal, values unsafe.Pointer, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.ttext_unnest(temp._inner, (***C.text)(unsafe.Pointer(values)), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// FloatDegrees wraps MEOS C function float_degrees.
func FloatDegrees(value float64, normalize bool) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.float_degrees(C.double(value), C.bool(normalize))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// FloatRound wraps MEOS C function float_round.
func FloatRound(d float64, maxdd int) (_r0 float64, _err error) {
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "FloatRound(maxdd)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.float_round(C.double(d), C.int(_n_maxdd))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TemparrRound wraps MEOS C function temparr_round.
func TemparrRound(temparr unsafe.Pointer, count int, maxdd int) (_r0 unsafe.Pointer, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TemparrRound(count)"); _err != nil {
		return
	}
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "TemparrRound(maxdd)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.temparr_round((**C.Temporal)(unsafe.Pointer(temparr)), C.int(_n_count), C.int(_n_maxdd))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TemporalOccurrence wraps MEOS C function temporal_occurrence.
func TemporalOccurrence(temp *Temporal, reference int64, origin int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_occurrence(temp._inner, C.TimestampTz(reference), C.TimestampTz(origin))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalOccurrenceOrigins wraps MEOS C function temporal_occurrence_origins.
func TemporalOccurrenceOrigins(temp *Temporal, reference int64, origins *Set, s *Span) (_r0 *Set, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_occurrence_origins(temp._inner, C.TimestampTz(reference), origins._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Set{_inner: _cret}, nil
}

// TemporalOccurrences wraps MEOS C function temporal_occurrences.
func TemporalOccurrences(temp *Temporal, reference int64, origins *Set, s *Span, occ_origins unsafe.Pointer, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_occurrences(temp._inner, C.TimestampTz(reference), origins._inner, s._inner, (**C.TimestampTz)(unsafe.Pointer(occ_origins)), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TemporalOccurrencesRows wraps MEOS C function temporal_occurrences_rows.
func TemporalOccurrencesRows(origins float64, origins_length float64, duration float64, s *Span) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_occurrences_rows(C.double(origins), C.double(origins_length), C.double(duration), s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TemporalRound wraps MEOS C function temporal_round.
func TemporalRound(temp *Temporal, maxdd int) (_r0 *Temporal, _err error) {
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "TemporalRound(maxdd)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.temporal_round(temp._inner, C.int(_n_maxdd))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalScaleTime wraps MEOS C function temporal_scale_time.
func TemporalScaleTime(temp *Temporal, duration *Interval) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_scale_time(temp._inner, duration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalSetInterp wraps MEOS C function temporal_set_interp.
func TemporalSetInterp(temp *Temporal, interp InterpType) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_set_interp(temp._inner, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalShiftScaleTime wraps MEOS C function temporal_shift_scale_time.
func TemporalShiftScaleTime(temp *Temporal, shift *Interval, duration *Interval) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_shift_scale_time(temp._inner, shift._inner, duration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalShiftTime wraps MEOS C function temporal_shift_time.
func TemporalShiftTime(temp *Temporal, shift *Interval) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_shift_time(temp._inner, shift._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalAsTinstant wraps MEOS C function temporal_as_tinstant.
func TemporalAsTinstant(temp *Temporal) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_as_tinstant(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TemporalAsTsequence wraps MEOS C function temporal_as_tsequence.
func TemporalAsTsequence(temp *Temporal, interp InterpType) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_as_tsequence(temp._inner, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TemporalAsTsequenceset wraps MEOS C function temporal_as_tsequenceset.
func TemporalAsTsequenceset(temp *Temporal, interp InterpType) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_as_tsequenceset(temp._inner, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TfloatCeil wraps MEOS C function tfloat_ceil.
func TfloatCeil(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_ceil(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatDegrees wraps MEOS C function tfloat_degrees.
func TfloatDegrees(temp *Temporal, normalize bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_degrees(temp._inner, C.bool(normalize))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatFloor wraps MEOS C function tfloat_floor.
func TfloatFloor(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_floor(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatRadians wraps MEOS C function tfloat_radians.
func TfloatRadians(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_radians(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatScaleValue wraps MEOS C function tfloat_scale_value.
func TfloatScaleValue(temp *Temporal, width float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_scale_value(temp._inner, C.double(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatShiftScaleValue wraps MEOS C function tfloat_shift_scale_value.
func TfloatShiftScaleValue(temp *Temporal, shift float64, width float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_shift_scale_value(temp._inner, C.double(shift), C.double(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatShiftValue wraps MEOS C function tfloat_shift_value.
func TfloatShiftValue(temp *Temporal, shift float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_shift_value(temp._inner, C.double(shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TintScaleValue wraps MEOS C function tint_scale_value.
func TintScaleValue(temp *Temporal, width int32) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_scale_value(temp._inner, C.int32_t(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TbigintScaleValue wraps MEOS C function tbigint_scale_value.
func TbigintScaleValue(temp *Temporal, width int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_scale_value(temp._inner, C.int64_t(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TintShiftScaleValue wraps MEOS C function tint_shift_scale_value.
func TintShiftScaleValue(temp *Temporal, shift int32, width int32) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_shift_scale_value(temp._inner, C.int32_t(shift), C.int32_t(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TbigintShiftScaleValue wraps MEOS C function tbigint_shift_scale_value.
func TbigintShiftScaleValue(temp *Temporal, shift int64, width int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_shift_scale_value(temp._inner, C.int64_t(shift), C.int64_t(width))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TintShiftValue wraps MEOS C function tint_shift_value.
func TintShiftValue(temp *Temporal, shift int32) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_shift_value(temp._inner, C.int32_t(shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TbigintShiftValue wraps MEOS C function tbigint_shift_value.
func TbigintShiftValue(temp *Temporal, shift int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_shift_value(temp._inner, C.int64_t(shift))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalAppendTinstant wraps MEOS C function temporal_append_tinstant.
func TemporalAppendTinstant(temp *Temporal, inst *TInstant, interp InterpType, maxdist float64, maxt *Interval, expand bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_append_tinstant(temp._inner, inst._inner, C.interpType(interp), C.double(maxdist), maxt.Inner(), C.bool(expand))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalAppendTsequence wraps MEOS C function temporal_append_tsequence.
func TemporalAppendTsequence(temp *Temporal, seq *TSequence, expand bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_append_tsequence(temp._inner, seq._inner, C.bool(expand))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalDeleteTimestamptz wraps MEOS C function temporal_delete_timestamptz.
func TemporalDeleteTimestamptz(temp *Temporal, t int64, connect bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_delete_timestamptz(temp._inner, C.TimestampTz(t), C.bool(connect))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalDeleteTstzset wraps MEOS C function temporal_delete_tstzset.
func TemporalDeleteTstzset(temp *Temporal, s *Set, connect bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_delete_tstzset(temp._inner, s._inner, C.bool(connect))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalDeleteTstzspan wraps MEOS C function temporal_delete_tstzspan.
func TemporalDeleteTstzspan(temp *Temporal, s *Span, connect bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_delete_tstzspan(temp._inner, s._inner, C.bool(connect))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalDeleteTstzspanset wraps MEOS C function temporal_delete_tstzspanset.
func TemporalDeleteTstzspanset(temp *Temporal, ss *SpanSet, connect bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_delete_tstzspanset(temp._inner, ss._inner, C.bool(connect))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalInsert wraps MEOS C function temporal_insert.
func TemporalInsert(temp1 *Temporal, temp2 *Temporal, connect bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_insert(temp1._inner, temp2._inner, C.bool(connect))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalMerge wraps MEOS C function temporal_merge.
func TemporalMerge(temp1 *Temporal, temp2 *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_merge(temp1.Inner(), temp2.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalMergeArray wraps MEOS C function temporal_merge_array.
func TemporalMergeArray(temparr unsafe.Pointer, count int) (_r0 *Temporal, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "TemporalMergeArray(count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.temporal_merge_array((**C.Temporal)(unsafe.Pointer(temparr)), C.int(_n_count))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalUpdate wraps MEOS C function temporal_update.
func TemporalUpdate(temp1 *Temporal, temp2 *Temporal, connect bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_update(temp1._inner, temp2._inner, C.bool(connect))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TbigintAtValue wraps MEOS C function tbigint_at_value.
func TbigintAtValue(temp *Temporal, i int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_at_value(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TbigintMinusValue wraps MEOS C function tbigint_minus_value.
func TbigintMinusValue(temp *Temporal, i int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_minus_value(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TboolAtValue wraps MEOS C function tbool_at_value.
func TboolAtValue(temp *Temporal, b bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tbool_at_value(temp._inner, C.bool(b))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TboolMinusValue wraps MEOS C function tbool_minus_value.
func TboolMinusValue(temp *Temporal, b bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tbool_minus_value(temp._inner, C.bool(b))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalAfterTimestamptz wraps MEOS C function temporal_after_timestamptz.
func TemporalAfterTimestamptz(temp *Temporal, t int64, strict bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_after_timestamptz(temp._inner, C.TimestampTz(t), C.bool(strict))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalAtMax wraps MEOS C function temporal_at_max.
func TemporalAtMax(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_at_max(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalAtMin wraps MEOS C function temporal_at_min.
func TemporalAtMin(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_at_min(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalAtTimestamptz wraps MEOS C function temporal_at_timestamptz.
func TemporalAtTimestamptz(temp *Temporal, t int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_at_timestamptz(temp._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalAtTstzset wraps MEOS C function temporal_at_tstzset.
func TemporalAtTstzset(temp *Temporal, s *Set) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_at_tstzset(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalAtTstzspan wraps MEOS C function temporal_at_tstzspan.
func TemporalAtTstzspan(temp *Temporal, s *Span) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_at_tstzspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalAtTstzspanset wraps MEOS C function temporal_at_tstzspanset.
func TemporalAtTstzspanset(temp *Temporal, ss *SpanSet) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_at_tstzspanset(temp._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalAtValues wraps MEOS C function temporal_at_values.
func TemporalAtValues(temp *Temporal, set *Set) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_at_values(temp._inner, set._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalBeforeTimestamptz wraps MEOS C function temporal_before_timestamptz.
func TemporalBeforeTimestamptz(temp *Temporal, t int64, strict bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_before_timestamptz(temp._inner, C.TimestampTz(t), C.bool(strict))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalMinusMax wraps MEOS C function temporal_minus_max.
func TemporalMinusMax(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_minus_max(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalMinusMin wraps MEOS C function temporal_minus_min.
func TemporalMinusMin(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_minus_min(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalMinusTimestamptz wraps MEOS C function temporal_minus_timestamptz.
func TemporalMinusTimestamptz(temp *Temporal, t int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_minus_timestamptz(temp._inner, C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalMinusTstzset wraps MEOS C function temporal_minus_tstzset.
func TemporalMinusTstzset(temp *Temporal, s *Set) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_minus_tstzset(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalMinusTstzspan wraps MEOS C function temporal_minus_tstzspan.
func TemporalMinusTstzspan(temp *Temporal, s *Span) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_minus_tstzspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalMinusTstzspanset wraps MEOS C function temporal_minus_tstzspanset.
func TemporalMinusTstzspanset(temp *Temporal, ss *SpanSet) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_minus_tstzspanset(temp._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalMinusValues wraps MEOS C function temporal_minus_values.
func TemporalMinusValues(temp *Temporal, set *Set) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_minus_values(temp._inner, set._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatAtValue wraps MEOS C function tfloat_at_value.
func TfloatAtValue(temp *Temporal, d float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_at_value(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatMinusValue wraps MEOS C function tfloat_minus_value.
func TfloatMinusValue(temp *Temporal, d float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_minus_value(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TintAtValue wraps MEOS C function tint_at_value.
func TintAtValue(temp *Temporal, i int32) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_at_value(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TintMinusValue wraps MEOS C function tint_minus_value.
func TintMinusValue(temp *Temporal, i int32) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_minus_value(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TnumberAtSpan wraps MEOS C function tnumber_at_span.
func TnumberAtSpan(temp *Temporal, span *Span) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_at_span(temp._inner, span._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TnumberAtSpanset wraps MEOS C function tnumber_at_spanset.
func TnumberAtSpanset(temp *Temporal, ss *SpanSet) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_at_spanset(temp._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TnumberAtTBOX wraps MEOS C function tnumber_at_tbox.
func TnumberAtTBOX(temp *Temporal, bbox *TBox) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_at_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TnumberMinusSpan wraps MEOS C function tnumber_minus_span.
func TnumberMinusSpan(temp *Temporal, span *Span) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_minus_span(temp._inner, span._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TnumberMinusSpanset wraps MEOS C function tnumber_minus_spanset.
func TnumberMinusSpanset(temp *Temporal, ss *SpanSet) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_minus_spanset(temp._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TnumberMinusTBOX wraps MEOS C function tnumber_minus_tbox.
func TnumberMinusTBOX(temp *Temporal, bbox *TBox) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_minus_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TtextAtValue wraps MEOS C function ttext_at_value.
func TtextAtValue(temp *Temporal, txt string) (_r0 *Temporal, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ttext_at_value(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TtextMinusValue wraps MEOS C function ttext_minus_value.
func TtextMinusValue(temp *Temporal, txt string) (_r0 *Temporal, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ttext_minus_value(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalCmp wraps MEOS C function temporal_cmp.
func TemporalCmp(temp1 *Temporal, temp2 *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_cmp(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// TemporalEq wraps MEOS C function temporal_eq.
func TemporalEq(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_eq(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TemporalGe wraps MEOS C function temporal_ge.
func TemporalGe(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_ge(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TemporalGt wraps MEOS C function temporal_gt.
func TemporalGt(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_gt(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TemporalLe wraps MEOS C function temporal_le.
func TemporalLe(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_le(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TemporalLt wraps MEOS C function temporal_lt.
func TemporalLt(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_lt(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TemporalNe wraps MEOS C function temporal_ne.
func TemporalNe(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_ne(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TemporalSortkey wraps MEOS C function temporal_sortkey.
func TemporalSortkey(temp *Temporal, size unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_sortkey(temp._inner, (*C.size_t)(unsafe.Pointer(size)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// AlwaysEqBoolTbool wraps MEOS C function always_eq_bool_tbool.
func AlwaysEqBoolTbool(b bool, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_eq_bool_tbool(C.bool(b), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysEqFloatTfloat wraps MEOS C function always_eq_float_tfloat.
func AlwaysEqFloatTfloat(d float64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_eq_float_tfloat(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysEqIntTint wraps MEOS C function always_eq_int_tint.
func AlwaysEqIntTint(i int32, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_eq_int_tint(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysEqTboolBool wraps MEOS C function always_eq_tbool_bool.
func AlwaysEqTboolBool(temp *Temporal, b bool) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_eq_tbool_bool(temp._inner, C.bool(b))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysEqTemporalTemporal wraps MEOS C function always_eq_temporal_temporal.
func AlwaysEqTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_eq_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysEqTextTtext wraps MEOS C function always_eq_text_ttext.
func AlwaysEqTextTtext(txt string, temp *Temporal) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.always_eq_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysEqTfloatFloat wraps MEOS C function always_eq_tfloat_float.
func AlwaysEqTfloatFloat(temp *Temporal, d float64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_eq_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysEqTintInt wraps MEOS C function always_eq_tint_int.
func AlwaysEqTintInt(temp *Temporal, i int32) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_eq_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysEqBigintTbigint wraps MEOS C function always_eq_bigint_tbigint.
func AlwaysEqBigintTbigint(i int64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_eq_bigint_tbigint(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysEqTbigintBigint wraps MEOS C function always_eq_tbigint_bigint.
func AlwaysEqTbigintBigint(temp *Temporal, i int64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_eq_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysEqTtextText wraps MEOS C function always_eq_ttext_text.
func AlwaysEqTtextText(temp *Temporal, txt string) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.always_eq_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGeFloatTfloat wraps MEOS C function always_ge_float_tfloat.
func AlwaysGeFloatTfloat(d float64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ge_float_tfloat(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGeIntTint wraps MEOS C function always_ge_int_tint.
func AlwaysGeIntTint(i int32, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ge_int_tint(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGeTemporalTemporal wraps MEOS C function always_ge_temporal_temporal.
func AlwaysGeTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ge_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGeTextTtext wraps MEOS C function always_ge_text_ttext.
func AlwaysGeTextTtext(txt string, temp *Temporal) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.always_ge_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGeTfloatFloat wraps MEOS C function always_ge_tfloat_float.
func AlwaysGeTfloatFloat(temp *Temporal, d float64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ge_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGeTintInt wraps MEOS C function always_ge_tint_int.
func AlwaysGeTintInt(temp *Temporal, i int32) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ge_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGeBigintTbigint wraps MEOS C function always_ge_bigint_tbigint.
func AlwaysGeBigintTbigint(i int64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ge_bigint_tbigint(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGeTbigintBigint wraps MEOS C function always_ge_tbigint_bigint.
func AlwaysGeTbigintBigint(temp *Temporal, i int64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ge_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGeTtextText wraps MEOS C function always_ge_ttext_text.
func AlwaysGeTtextText(temp *Temporal, txt string) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.always_ge_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGtFloatTfloat wraps MEOS C function always_gt_float_tfloat.
func AlwaysGtFloatTfloat(d float64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_gt_float_tfloat(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGtIntTint wraps MEOS C function always_gt_int_tint.
func AlwaysGtIntTint(i int32, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_gt_int_tint(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGtTemporalTemporal wraps MEOS C function always_gt_temporal_temporal.
func AlwaysGtTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_gt_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGtTextTtext wraps MEOS C function always_gt_text_ttext.
func AlwaysGtTextTtext(txt string, temp *Temporal) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.always_gt_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGtTfloatFloat wraps MEOS C function always_gt_tfloat_float.
func AlwaysGtTfloatFloat(temp *Temporal, d float64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_gt_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGtTintInt wraps MEOS C function always_gt_tint_int.
func AlwaysGtTintInt(temp *Temporal, i int32) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_gt_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGtBigintTbigint wraps MEOS C function always_gt_bigint_tbigint.
func AlwaysGtBigintTbigint(i int64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_gt_bigint_tbigint(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGtTbigintBigint wraps MEOS C function always_gt_tbigint_bigint.
func AlwaysGtTbigintBigint(temp *Temporal, i int64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_gt_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysGtTtextText wraps MEOS C function always_gt_ttext_text.
func AlwaysGtTtextText(temp *Temporal, txt string) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.always_gt_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLeFloatTfloat wraps MEOS C function always_le_float_tfloat.
func AlwaysLeFloatTfloat(d float64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_le_float_tfloat(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLeIntTint wraps MEOS C function always_le_int_tint.
func AlwaysLeIntTint(i int32, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_le_int_tint(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLeTemporalTemporal wraps MEOS C function always_le_temporal_temporal.
func AlwaysLeTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_le_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLeTextTtext wraps MEOS C function always_le_text_ttext.
func AlwaysLeTextTtext(txt string, temp *Temporal) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.always_le_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLeTfloatFloat wraps MEOS C function always_le_tfloat_float.
func AlwaysLeTfloatFloat(temp *Temporal, d float64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_le_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLeTintInt wraps MEOS C function always_le_tint_int.
func AlwaysLeTintInt(temp *Temporal, i int32) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_le_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLeBigintTbigint wraps MEOS C function always_le_bigint_tbigint.
func AlwaysLeBigintTbigint(i int64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_le_bigint_tbigint(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLeTbigintBigint wraps MEOS C function always_le_tbigint_bigint.
func AlwaysLeTbigintBigint(temp *Temporal, i int64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_le_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLeTtextText wraps MEOS C function always_le_ttext_text.
func AlwaysLeTtextText(temp *Temporal, txt string) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.always_le_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLtFloatTfloat wraps MEOS C function always_lt_float_tfloat.
func AlwaysLtFloatTfloat(d float64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_lt_float_tfloat(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLtIntTint wraps MEOS C function always_lt_int_tint.
func AlwaysLtIntTint(i int32, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_lt_int_tint(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLtTemporalTemporal wraps MEOS C function always_lt_temporal_temporal.
func AlwaysLtTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_lt_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLtTextTtext wraps MEOS C function always_lt_text_ttext.
func AlwaysLtTextTtext(txt string, temp *Temporal) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.always_lt_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLtTfloatFloat wraps MEOS C function always_lt_tfloat_float.
func AlwaysLtTfloatFloat(temp *Temporal, d float64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_lt_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLtTintInt wraps MEOS C function always_lt_tint_int.
func AlwaysLtTintInt(temp *Temporal, i int32) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_lt_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLtBigintTbigint wraps MEOS C function always_lt_bigint_tbigint.
func AlwaysLtBigintTbigint(i int64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_lt_bigint_tbigint(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLtTbigintBigint wraps MEOS C function always_lt_tbigint_bigint.
func AlwaysLtTbigintBigint(temp *Temporal, i int64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_lt_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysLtTtextText wraps MEOS C function always_lt_ttext_text.
func AlwaysLtTtextText(temp *Temporal, txt string) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.always_lt_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysNeBoolTbool wraps MEOS C function always_ne_bool_tbool.
func AlwaysNeBoolTbool(b bool, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ne_bool_tbool(C.bool(b), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysNeFloatTfloat wraps MEOS C function always_ne_float_tfloat.
func AlwaysNeFloatTfloat(d float64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ne_float_tfloat(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysNeIntTint wraps MEOS C function always_ne_int_tint.
func AlwaysNeIntTint(i int32, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ne_int_tint(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysNeTboolBool wraps MEOS C function always_ne_tbool_bool.
func AlwaysNeTboolBool(temp *Temporal, b bool) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ne_tbool_bool(temp._inner, C.bool(b))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysNeTemporalTemporal wraps MEOS C function always_ne_temporal_temporal.
func AlwaysNeTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ne_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysNeTextTtext wraps MEOS C function always_ne_text_ttext.
func AlwaysNeTextTtext(txt string, temp *Temporal) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.always_ne_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysNeTfloatFloat wraps MEOS C function always_ne_tfloat_float.
func AlwaysNeTfloatFloat(temp *Temporal, d float64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ne_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysNeTintInt wraps MEOS C function always_ne_tint_int.
func AlwaysNeTintInt(temp *Temporal, i int32) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ne_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysNeBigintTbigint wraps MEOS C function always_ne_bigint_tbigint.
func AlwaysNeBigintTbigint(i int64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ne_bigint_tbigint(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysNeTbigintBigint wraps MEOS C function always_ne_tbigint_bigint.
func AlwaysNeTbigintBigint(temp *Temporal, i int64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_ne_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysNeTtextText wraps MEOS C function always_ne_ttext_text.
func AlwaysNeTtextText(temp *Temporal, txt string) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.always_ne_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysOverlapsTBOXTnumber wraps MEOS C function always_overlaps_tbox_tnumber.
func AlwaysOverlapsTBOXTnumber(bbox *TBox, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_overlaps_tbox_tnumber(bbox._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysOverlapsTemporalTemporal wraps MEOS C function always_overlaps_temporal_temporal.
func AlwaysOverlapsTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_overlaps_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysOverlapsTemporalTstzspan wraps MEOS C function always_overlaps_temporal_tstzspan.
func AlwaysOverlapsTemporalTstzspan(temp *Temporal, s *Span) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_overlaps_temporal_tstzspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysOverlapsTemporalTstzspanset wraps MEOS C function always_overlaps_temporal_tstzspanset.
func AlwaysOverlapsTemporalTstzspanset(temp *Temporal, ss *SpanSet) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_overlaps_temporal_tstzspanset(temp._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysOverlapsTnumberTBOX wraps MEOS C function always_overlaps_tnumber_tbox.
func AlwaysOverlapsTnumberTBOX(temp *Temporal, bbox *TBox) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_overlaps_tnumber_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysOverlapsTstzspanTemporal wraps MEOS C function always_overlaps_tstzspan_temporal.
func AlwaysOverlapsTstzspanTemporal(s *Span, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_overlaps_tstzspan_temporal(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// AlwaysOverlapsTstzspansetTemporal wraps MEOS C function always_overlaps_tstzspanset_temporal.
func AlwaysOverlapsTstzspansetTemporal(ss *SpanSet, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.always_overlaps_tstzspanset_temporal(ss._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverEqBoolTbool wraps MEOS C function ever_eq_bool_tbool.
func EverEqBoolTbool(b bool, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_eq_bool_tbool(C.bool(b), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverEqFloatTfloat wraps MEOS C function ever_eq_float_tfloat.
func EverEqFloatTfloat(d float64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_eq_float_tfloat(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverEqIntTint wraps MEOS C function ever_eq_int_tint.
func EverEqIntTint(i int32, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_eq_int_tint(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverEqTboolBool wraps MEOS C function ever_eq_tbool_bool.
func EverEqTboolBool(temp *Temporal, b bool) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_eq_tbool_bool(temp._inner, C.bool(b))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverEqTemporalTemporal wraps MEOS C function ever_eq_temporal_temporal.
func EverEqTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_eq_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverEqTextTtext wraps MEOS C function ever_eq_text_ttext.
func EverEqTextTtext(txt string, temp *Temporal) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ever_eq_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverEqTfloatFloat wraps MEOS C function ever_eq_tfloat_float.
func EverEqTfloatFloat(temp *Temporal, d float64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_eq_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverEqTintInt wraps MEOS C function ever_eq_tint_int.
func EverEqTintInt(temp *Temporal, i int32) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_eq_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverEqBigintTbigint wraps MEOS C function ever_eq_bigint_tbigint.
func EverEqBigintTbigint(i int64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_eq_bigint_tbigint(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverEqTbigintBigint wraps MEOS C function ever_eq_tbigint_bigint.
func EverEqTbigintBigint(temp *Temporal, i int64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_eq_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverEqTtextText wraps MEOS C function ever_eq_ttext_text.
func EverEqTtextText(temp *Temporal, txt string) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ever_eq_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGeFloatTfloat wraps MEOS C function ever_ge_float_tfloat.
func EverGeFloatTfloat(d float64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ge_float_tfloat(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGeIntTint wraps MEOS C function ever_ge_int_tint.
func EverGeIntTint(i int32, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ge_int_tint(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGeTemporalTemporal wraps MEOS C function ever_ge_temporal_temporal.
func EverGeTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ge_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGeTextTtext wraps MEOS C function ever_ge_text_ttext.
func EverGeTextTtext(txt string, temp *Temporal) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ever_ge_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGeTfloatFloat wraps MEOS C function ever_ge_tfloat_float.
func EverGeTfloatFloat(temp *Temporal, d float64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ge_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGeTintInt wraps MEOS C function ever_ge_tint_int.
func EverGeTintInt(temp *Temporal, i int32) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ge_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGeBigintTbigint wraps MEOS C function ever_ge_bigint_tbigint.
func EverGeBigintTbigint(i int64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ge_bigint_tbigint(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGeTbigintBigint wraps MEOS C function ever_ge_tbigint_bigint.
func EverGeTbigintBigint(temp *Temporal, i int64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ge_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGeTtextText wraps MEOS C function ever_ge_ttext_text.
func EverGeTtextText(temp *Temporal, txt string) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ever_ge_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGtFloatTfloat wraps MEOS C function ever_gt_float_tfloat.
func EverGtFloatTfloat(d float64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_gt_float_tfloat(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGtIntTint wraps MEOS C function ever_gt_int_tint.
func EverGtIntTint(i int32, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_gt_int_tint(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGtTemporalTemporal wraps MEOS C function ever_gt_temporal_temporal.
func EverGtTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_gt_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGtTextTtext wraps MEOS C function ever_gt_text_ttext.
func EverGtTextTtext(txt string, temp *Temporal) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ever_gt_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGtTfloatFloat wraps MEOS C function ever_gt_tfloat_float.
func EverGtTfloatFloat(temp *Temporal, d float64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_gt_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGtTintInt wraps MEOS C function ever_gt_tint_int.
func EverGtTintInt(temp *Temporal, i int32) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_gt_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGtBigintTbigint wraps MEOS C function ever_gt_bigint_tbigint.
func EverGtBigintTbigint(i int64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_gt_bigint_tbigint(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGtTbigintBigint wraps MEOS C function ever_gt_tbigint_bigint.
func EverGtTbigintBigint(temp *Temporal, i int64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_gt_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverGtTtextText wraps MEOS C function ever_gt_ttext_text.
func EverGtTtextText(temp *Temporal, txt string) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ever_gt_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLeFloatTfloat wraps MEOS C function ever_le_float_tfloat.
func EverLeFloatTfloat(d float64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_le_float_tfloat(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLeIntTint wraps MEOS C function ever_le_int_tint.
func EverLeIntTint(i int32, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_le_int_tint(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLeTemporalTemporal wraps MEOS C function ever_le_temporal_temporal.
func EverLeTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_le_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLeTextTtext wraps MEOS C function ever_le_text_ttext.
func EverLeTextTtext(txt string, temp *Temporal) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ever_le_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLeTfloatFloat wraps MEOS C function ever_le_tfloat_float.
func EverLeTfloatFloat(temp *Temporal, d float64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_le_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLeTintInt wraps MEOS C function ever_le_tint_int.
func EverLeTintInt(temp *Temporal, i int32) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_le_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLeBigintTbigint wraps MEOS C function ever_le_bigint_tbigint.
func EverLeBigintTbigint(i int64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_le_bigint_tbigint(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLeTbigintBigint wraps MEOS C function ever_le_tbigint_bigint.
func EverLeTbigintBigint(temp *Temporal, i int64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_le_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLeTtextText wraps MEOS C function ever_le_ttext_text.
func EverLeTtextText(temp *Temporal, txt string) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ever_le_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLtFloatTfloat wraps MEOS C function ever_lt_float_tfloat.
func EverLtFloatTfloat(d float64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_lt_float_tfloat(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLtIntTint wraps MEOS C function ever_lt_int_tint.
func EverLtIntTint(i int32, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_lt_int_tint(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLtTemporalTemporal wraps MEOS C function ever_lt_temporal_temporal.
func EverLtTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_lt_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLtTextTtext wraps MEOS C function ever_lt_text_ttext.
func EverLtTextTtext(txt string, temp *Temporal) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ever_lt_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLtTfloatFloat wraps MEOS C function ever_lt_tfloat_float.
func EverLtTfloatFloat(temp *Temporal, d float64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_lt_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLtTintInt wraps MEOS C function ever_lt_tint_int.
func EverLtTintInt(temp *Temporal, i int32) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_lt_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLtBigintTbigint wraps MEOS C function ever_lt_bigint_tbigint.
func EverLtBigintTbigint(i int64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_lt_bigint_tbigint(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLtTbigintBigint wraps MEOS C function ever_lt_tbigint_bigint.
func EverLtTbigintBigint(temp *Temporal, i int64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_lt_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverLtTtextText wraps MEOS C function ever_lt_ttext_text.
func EverLtTtextText(temp *Temporal, txt string) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ever_lt_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverNeBoolTbool wraps MEOS C function ever_ne_bool_tbool.
func EverNeBoolTbool(b bool, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ne_bool_tbool(C.bool(b), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverNeFloatTfloat wraps MEOS C function ever_ne_float_tfloat.
func EverNeFloatTfloat(d float64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ne_float_tfloat(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverNeIntTint wraps MEOS C function ever_ne_int_tint.
func EverNeIntTint(i int32, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ne_int_tint(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverNeTboolBool wraps MEOS C function ever_ne_tbool_bool.
func EverNeTboolBool(temp *Temporal, b bool) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ne_tbool_bool(temp._inner, C.bool(b))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverNeTemporalTemporal wraps MEOS C function ever_ne_temporal_temporal.
func EverNeTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ne_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverNeTextTtext wraps MEOS C function ever_ne_text_ttext.
func EverNeTextTtext(txt string, temp *Temporal) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ever_ne_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverNeTfloatFloat wraps MEOS C function ever_ne_tfloat_float.
func EverNeTfloatFloat(temp *Temporal, d float64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ne_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverNeTintInt wraps MEOS C function ever_ne_tint_int.
func EverNeTintInt(temp *Temporal, i int32) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ne_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverNeBigintTbigint wraps MEOS C function ever_ne_bigint_tbigint.
func EverNeBigintTbigint(i int64, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ne_bigint_tbigint(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverNeTbigintBigint wraps MEOS C function ever_ne_tbigint_bigint.
func EverNeTbigintBigint(temp *Temporal, i int64) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_ne_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverNeTtextText wraps MEOS C function ever_ne_ttext_text.
func EverNeTtextText(temp *Temporal, txt string) (_r0 int, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.ever_ne_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverOverlapsTBOXTnumber wraps MEOS C function ever_overlaps_tbox_tnumber.
func EverOverlapsTBOXTnumber(bbox *TBox, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_overlaps_tbox_tnumber(bbox._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverOverlapsTemporalTemporal wraps MEOS C function ever_overlaps_temporal_temporal.
func EverOverlapsTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_overlaps_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverOverlapsTemporalTstzspan wraps MEOS C function ever_overlaps_temporal_tstzspan.
func EverOverlapsTemporalTstzspan(temp *Temporal, s *Span) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_overlaps_temporal_tstzspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverOverlapsTemporalTstzspanset wraps MEOS C function ever_overlaps_temporal_tstzspanset.
func EverOverlapsTemporalTstzspanset(temp *Temporal, ss *SpanSet) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_overlaps_temporal_tstzspanset(temp._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverOverlapsTnumberTBOX wraps MEOS C function ever_overlaps_tnumber_tbox.
func EverOverlapsTnumberTBOX(temp *Temporal, bbox *TBox) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_overlaps_tnumber_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverOverlapsTstzspanTemporal wraps MEOS C function ever_overlaps_tstzspan_temporal.
func EverOverlapsTstzspanTemporal(s *Span, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_overlaps_tstzspan_temporal(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// EverOverlapsTstzspansetTemporal wraps MEOS C function ever_overlaps_tstzspanset_temporal.
func EverOverlapsTstzspansetTemporal(ss *SpanSet, temp *Temporal) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.ever_overlaps_tstzspanset_temporal(ss._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// TeqBigintTbigint wraps MEOS C function teq_bigint_tbigint.
func TeqBigintTbigint(i int64, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.teq_bigint_tbigint(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TeqBoolTbool wraps MEOS C function teq_bool_tbool.
func TeqBoolTbool(b bool, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.teq_bool_tbool(C.bool(b), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TeqFloatTfloat wraps MEOS C function teq_float_tfloat.
func TeqFloatTfloat(d float64, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.teq_float_tfloat(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TeqIntTint wraps MEOS C function teq_int_tint.
func TeqIntTint(i int32, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.teq_int_tint(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TeqTbigintBigint wraps MEOS C function teq_tbigint_bigint.
func TeqTbigintBigint(temp *Temporal, i int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.teq_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TeqTboolBool wraps MEOS C function teq_tbool_bool.
func TeqTboolBool(temp *Temporal, b bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.teq_tbool_bool(temp._inner, C.bool(b))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TeqTemporalTemporal wraps MEOS C function teq_temporal_temporal.
func TeqTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.teq_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TeqTextTtext wraps MEOS C function teq_text_ttext.
func TeqTextTtext(txt string, temp *Temporal) (_r0 *Temporal, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.teq_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TeqTfloatFloat wraps MEOS C function teq_tfloat_float.
func TeqTfloatFloat(temp *Temporal, d float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.teq_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TeqTintInt wraps MEOS C function teq_tint_int.
func TeqTintInt(temp *Temporal, i int32) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.teq_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TeqTtextText wraps MEOS C function teq_ttext_text.
func TeqTtextText(temp *Temporal, txt string) (_r0 *Temporal, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.teq_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeBigintTbigint wraps MEOS C function tge_bigint_tbigint.
func TgeBigintTbigint(i int64, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tge_bigint_tbigint(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeFloatTfloat wraps MEOS C function tge_float_tfloat.
func TgeFloatTfloat(d float64, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tge_float_tfloat(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeIntTint wraps MEOS C function tge_int_tint.
func TgeIntTint(i int32, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tge_int_tint(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeTemporalTemporal wraps MEOS C function tge_temporal_temporal.
func TgeTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tge_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeTextTtext wraps MEOS C function tge_text_ttext.
func TgeTextTtext(txt string, temp *Temporal) (_r0 *Temporal, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.tge_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeTbigintBigint wraps MEOS C function tge_tbigint_bigint.
func TgeTbigintBigint(temp *Temporal, i int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tge_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeTfloatFloat wraps MEOS C function tge_tfloat_float.
func TgeTfloatFloat(temp *Temporal, d float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tge_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeTintInt wraps MEOS C function tge_tint_int.
func TgeTintInt(temp *Temporal, i int32) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tge_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeTtextText wraps MEOS C function tge_ttext_text.
func TgeTtextText(temp *Temporal, txt string) (_r0 *Temporal, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.tge_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgtBigintTbigint wraps MEOS C function tgt_bigint_tbigint.
func TgtBigintTbigint(i int64, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tgt_bigint_tbigint(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgtFloatTfloat wraps MEOS C function tgt_float_tfloat.
func TgtFloatTfloat(d float64, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tgt_float_tfloat(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgtIntTint wraps MEOS C function tgt_int_tint.
func TgtIntTint(i int32, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tgt_int_tint(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgtTemporalTemporal wraps MEOS C function tgt_temporal_temporal.
func TgtTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tgt_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgtTextTtext wraps MEOS C function tgt_text_ttext.
func TgtTextTtext(txt string, temp *Temporal) (_r0 *Temporal, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.tgt_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgtTbigintBigint wraps MEOS C function tgt_tbigint_bigint.
func TgtTbigintBigint(temp *Temporal, i int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tgt_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgtTfloatFloat wraps MEOS C function tgt_tfloat_float.
func TgtTfloatFloat(temp *Temporal, d float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tgt_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgtTintInt wraps MEOS C function tgt_tint_int.
func TgtTintInt(temp *Temporal, i int32) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tgt_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgtTtextText wraps MEOS C function tgt_ttext_text.
func TgtTtextText(temp *Temporal, txt string) (_r0 *Temporal, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.tgt_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TleBigintTbigint wraps MEOS C function tle_bigint_tbigint.
func TleBigintTbigint(i int64, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tle_bigint_tbigint(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TleFloatTfloat wraps MEOS C function tle_float_tfloat.
func TleFloatTfloat(d float64, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tle_float_tfloat(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TleIntTint wraps MEOS C function tle_int_tint.
func TleIntTint(i int32, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tle_int_tint(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TleTemporalTemporal wraps MEOS C function tle_temporal_temporal.
func TleTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tle_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TleTextTtext wraps MEOS C function tle_text_ttext.
func TleTextTtext(txt string, temp *Temporal) (_r0 *Temporal, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.tle_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TleTbigintBigint wraps MEOS C function tle_tbigint_bigint.
func TleTbigintBigint(temp *Temporal, i int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tle_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TleTfloatFloat wraps MEOS C function tle_tfloat_float.
func TleTfloatFloat(temp *Temporal, d float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tle_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TleTintInt wraps MEOS C function tle_tint_int.
func TleTintInt(temp *Temporal, i int32) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tle_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TleTtextText wraps MEOS C function tle_ttext_text.
func TleTtextText(temp *Temporal, txt string) (_r0 *Temporal, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.tle_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TltBigintTbigint wraps MEOS C function tlt_bigint_tbigint.
func TltBigintTbigint(i int64, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tlt_bigint_tbigint(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TltFloatTfloat wraps MEOS C function tlt_float_tfloat.
func TltFloatTfloat(d float64, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tlt_float_tfloat(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TltIntTint wraps MEOS C function tlt_int_tint.
func TltIntTint(i int32, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tlt_int_tint(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TltTemporalTemporal wraps MEOS C function tlt_temporal_temporal.
func TltTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tlt_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TltTextTtext wraps MEOS C function tlt_text_ttext.
func TltTextTtext(txt string, temp *Temporal) (_r0 *Temporal, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.tlt_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TltTbigintBigint wraps MEOS C function tlt_tbigint_bigint.
func TltTbigintBigint(temp *Temporal, i int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tlt_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TltTfloatFloat wraps MEOS C function tlt_tfloat_float.
func TltTfloatFloat(temp *Temporal, d float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tlt_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TltTintInt wraps MEOS C function tlt_tint_int.
func TltTintInt(temp *Temporal, i int32) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tlt_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TltTtextText wraps MEOS C function tlt_ttext_text.
func TltTtextText(temp *Temporal, txt string) (_r0 *Temporal, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.tlt_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TneBigintTbigint wraps MEOS C function tne_bigint_tbigint.
func TneBigintTbigint(i int64, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tne_bigint_tbigint(C.int64_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TneBoolTbool wraps MEOS C function tne_bool_tbool.
func TneBoolTbool(b bool, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tne_bool_tbool(C.bool(b), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TneFloatTfloat wraps MEOS C function tne_float_tfloat.
func TneFloatTfloat(d float64, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tne_float_tfloat(C.double(d), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TneIntTint wraps MEOS C function tne_int_tint.
func TneIntTint(i int32, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tne_int_tint(C.int32_t(i), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TneTbigintBigint wraps MEOS C function tne_tbigint_bigint.
func TneTbigintBigint(temp *Temporal, i int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tne_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TneTboolBool wraps MEOS C function tne_tbool_bool.
func TneTboolBool(temp *Temporal, b bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tne_tbool_bool(temp._inner, C.bool(b))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TneTemporalTemporal wraps MEOS C function tne_temporal_temporal.
func TneTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tne_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TneTextTtext wraps MEOS C function tne_text_ttext.
func TneTextTtext(txt string, temp *Temporal) (_r0 *Temporal, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.tne_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TneTfloatFloat wraps MEOS C function tne_tfloat_float.
func TneTfloatFloat(temp *Temporal, d float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tne_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TneTintInt wraps MEOS C function tne_tint_int.
func TneTintInt(temp *Temporal, i int32) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tne_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TneTtextText wraps MEOS C function tne_ttext_text.
func TneTtextText(temp *Temporal, txt string) (_r0 *Temporal, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.tne_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalSpans wraps MEOS C function temporal_spans.
func TemporalSpans(temp *Temporal, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_spans(temp._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TemporalMergeEachNSpans wraps MEOS C function temporal_merge_each_n_spans.
func TemporalMergeEachNSpans(temp *Temporal, elem_count int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_elem_count int32
	if _n_elem_count, _err = Int32Of(elem_count, "TemporalMergeEachNSpans(elem_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.temporal_merge_each_n_spans(temp._inner, C.int(_n_elem_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TemporalMergeNSpans wraps MEOS C function temporal_merge_n_spans.
func TemporalMergeNSpans(temp *Temporal, span_count int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_span_count int32
	if _n_span_count, _err = Int32Of(span_count, "TemporalMergeNSpans(span_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.temporal_merge_n_spans(temp._inner, C.int(_n_span_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TemporalMergeQuerySpans wraps MEOS C function temporal_merge_query_spans.
func TemporalMergeQuerySpans(temp *Temporal, query *Span, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_merge_query_spans(temp._inner, query._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TemporalSplitEachNSpans wraps MEOS C function temporal_split_each_n_spans.
func TemporalSplitEachNSpans(temp *Temporal, elem_count int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_elem_count int32
	if _n_elem_count, _err = Int32Of(elem_count, "TemporalSplitEachNSpans(elem_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.temporal_split_each_n_spans(temp._inner, C.int(_n_elem_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TemporalSplitNSpans wraps MEOS C function temporal_split_n_spans.
func TemporalSplitNSpans(temp *Temporal, span_count int, count unsafe.Pointer) (_r0 *Span, _err error) {
	var _n_span_count int32
	if _n_span_count, _err = Int32Of(span_count, "TemporalSplitNSpans(span_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.temporal_split_n_spans(temp._inner, C.int(_n_span_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TnumberMergeEachNTboxes wraps MEOS C function tnumber_merge_each_n_tboxes.
func TnumberMergeEachNTboxes(temp *Temporal, elem_count int, count unsafe.Pointer) (_r0 *TBox, _err error) {
	var _n_elem_count int32
	if _n_elem_count, _err = Int32Of(elem_count, "TnumberMergeEachNTboxes(elem_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tnumber_merge_each_n_tboxes(temp._inner, C.int(_n_elem_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberMergeNTboxes wraps MEOS C function tnumber_merge_n_tboxes.
func TnumberMergeNTboxes(temp *Temporal, box_count int, count unsafe.Pointer) (_r0 *TBox, _err error) {
	var _n_box_count int32
	if _n_box_count, _err = Int32Of(box_count, "TnumberMergeNTboxes(box_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tnumber_merge_n_tboxes(temp._inner, C.int(_n_box_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberMergeQueryTboxes wraps MEOS C function tnumber_merge_query_tboxes.
func TnumberMergeQueryTboxes(temp *Temporal, query *TBox, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_merge_query_tboxes(temp._inner, query._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberSplitEachNTboxes wraps MEOS C function tnumber_split_each_n_tboxes.
func TnumberSplitEachNTboxes(temp *Temporal, elem_count int, count unsafe.Pointer) (_r0 *TBox, _err error) {
	var _n_elem_count int32
	if _n_elem_count, _err = Int32Of(elem_count, "TnumberSplitEachNTboxes(elem_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tnumber_split_each_n_tboxes(temp._inner, C.int(_n_elem_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberSplitNTboxes wraps MEOS C function tnumber_split_n_tboxes.
func TnumberSplitNTboxes(temp *Temporal, box_count int, count unsafe.Pointer) (_r0 *TBox, _err error) {
	var _n_box_count int32
	if _n_box_count, _err = Int32Of(box_count, "TnumberSplitNTboxes(box_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tnumber_split_n_tboxes(temp._inner, C.int(_n_box_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberTboxes wraps MEOS C function tnumber_tboxes.
func TnumberTboxes(temp *Temporal, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_tboxes(temp._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// AdjacentNumspanTnumber wraps MEOS C function adjacent_numspan_tnumber.
func AdjacentNumspanTnumber(s *Span, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_numspan_tnumber(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentTBOXTnumber wraps MEOS C function adjacent_tbox_tnumber.
func AdjacentTBOXTnumber(bbox *TBox, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_tbox_tnumber(bbox._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentTemporalTemporal wraps MEOS C function adjacent_temporal_temporal.
func AdjacentTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentTemporalTstzspan wraps MEOS C function adjacent_temporal_tstzspan.
func AdjacentTemporalTstzspan(temp *Temporal, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_temporal_tstzspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentTemporalTstzspanset wraps MEOS C function adjacent_temporal_tstzspanset.
func AdjacentTemporalTstzspanset(temp *Temporal, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_temporal_tstzspanset(temp._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentTnumberNumspan wraps MEOS C function adjacent_tnumber_numspan.
func AdjacentTnumberNumspan(temp *Temporal, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_tnumber_numspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentTnumberTBOX wraps MEOS C function adjacent_tnumber_tbox.
func AdjacentTnumberTBOX(temp *Temporal, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_tnumber_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentTnumberTnumber wraps MEOS C function adjacent_tnumber_tnumber.
func AdjacentTnumberTnumber(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_tnumber_tnumber(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentTstzspanTemporal wraps MEOS C function adjacent_tstzspan_temporal.
func AdjacentTstzspanTemporal(s *Span, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_tstzspan_temporal(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AdjacentTstzspansetTemporal wraps MEOS C function adjacent_tstzspanset_temporal.
func AdjacentTstzspansetTemporal(ss *SpanSet, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.adjacent_tstzspanset_temporal(ss._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedNumspanTnumber wraps MEOS C function contained_numspan_tnumber.
func ContainedNumspanTnumber(s *Span, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_numspan_tnumber(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTBOXTnumber wraps MEOS C function contained_tbox_tnumber.
func ContainedTBOXTnumber(bbox *TBox, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_tbox_tnumber(bbox._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTemporalTemporal wraps MEOS C function contained_temporal_temporal.
func ContainedTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTemporalTstzspan wraps MEOS C function contained_temporal_tstzspan.
func ContainedTemporalTstzspan(temp *Temporal, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_temporal_tstzspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTemporalTstzspanset wraps MEOS C function contained_temporal_tstzspanset.
func ContainedTemporalTstzspanset(temp *Temporal, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_temporal_tstzspanset(temp._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTnumberNumspan wraps MEOS C function contained_tnumber_numspan.
func ContainedTnumberNumspan(temp *Temporal, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_tnumber_numspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTnumberTBOX wraps MEOS C function contained_tnumber_tbox.
func ContainedTnumberTBOX(temp *Temporal, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_tnumber_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTnumberTnumber wraps MEOS C function contained_tnumber_tnumber.
func ContainedTnumberTnumber(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_tnumber_tnumber(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTstzspanTemporal wraps MEOS C function contained_tstzspan_temporal.
func ContainedTstzspanTemporal(s *Span, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_tstzspan_temporal(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainedTstzspansetTemporal wraps MEOS C function contained_tstzspanset_temporal.
func ContainedTstzspansetTemporal(ss *SpanSet, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contained_tstzspanset_temporal(ss._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsNumspanTnumber wraps MEOS C function contains_numspan_tnumber.
func ContainsNumspanTnumber(s *Span, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_numspan_tnumber(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsTBOXTnumber wraps MEOS C function contains_tbox_tnumber.
func ContainsTBOXTnumber(bbox *TBox, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_tbox_tnumber(bbox._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsTemporalTstzspan wraps MEOS C function contains_temporal_tstzspan.
func ContainsTemporalTstzspan(temp *Temporal, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_temporal_tstzspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsTemporalTstzspanset wraps MEOS C function contains_temporal_tstzspanset.
func ContainsTemporalTstzspanset(temp *Temporal, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_temporal_tstzspanset(temp._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsTemporalTemporal wraps MEOS C function contains_temporal_temporal.
func ContainsTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsTnumberNumspan wraps MEOS C function contains_tnumber_numspan.
func ContainsTnumberNumspan(temp *Temporal, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_tnumber_numspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsTnumberTBOX wraps MEOS C function contains_tnumber_tbox.
func ContainsTnumberTBOX(temp *Temporal, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_tnumber_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsTnumberTnumber wraps MEOS C function contains_tnumber_tnumber.
func ContainsTnumberTnumber(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_tnumber_tnumber(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsTstzspanTemporal wraps MEOS C function contains_tstzspan_temporal.
func ContainsTstzspanTemporal(s *Span, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_tstzspan_temporal(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// ContainsTstzspansetTemporal wraps MEOS C function contains_tstzspanset_temporal.
func ContainsTstzspansetTemporal(ss *SpanSet, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.contains_tstzspanset_temporal(ss._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsNumspanTnumber wraps MEOS C function overlaps_numspan_tnumber.
func OverlapsNumspanTnumber(s *Span, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_numspan_tnumber(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsTBOXTnumber wraps MEOS C function overlaps_tbox_tnumber.
func OverlapsTBOXTnumber(bbox *TBox, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_tbox_tnumber(bbox._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsTemporalTemporal wraps MEOS C function overlaps_temporal_temporal.
func OverlapsTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TemporalTimeOverlaps wraps MEOS C function temporal_time_overlaps.
func TemporalTimeOverlaps(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_time_overlaps(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsTemporalTstzspan wraps MEOS C function overlaps_temporal_tstzspan.
func OverlapsTemporalTstzspan(temp *Temporal, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_temporal_tstzspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsTemporalTstzspanset wraps MEOS C function overlaps_temporal_tstzspanset.
func OverlapsTemporalTstzspanset(temp *Temporal, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_temporal_tstzspanset(temp._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsTnumberNumspan wraps MEOS C function overlaps_tnumber_numspan.
func OverlapsTnumberNumspan(temp *Temporal, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_tnumber_numspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsTnumberTBOX wraps MEOS C function overlaps_tnumber_tbox.
func OverlapsTnumberTBOX(temp *Temporal, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_tnumber_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsTnumberTnumber wraps MEOS C function overlaps_tnumber_tnumber.
func OverlapsTnumberTnumber(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_tnumber_tnumber(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsTstzspanTemporal wraps MEOS C function overlaps_tstzspan_temporal.
func OverlapsTstzspanTemporal(s *Span, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_tstzspan_temporal(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverlapsTstzspansetTemporal wraps MEOS C function overlaps_tstzspanset_temporal.
func OverlapsTstzspansetTemporal(ss *SpanSet, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overlaps_tstzspanset_temporal(ss._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SameNumspanTnumber wraps MEOS C function same_numspan_tnumber.
func SameNumspanTnumber(s *Span, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.same_numspan_tnumber(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SameTBOXTnumber wraps MEOS C function same_tbox_tnumber.
func SameTBOXTnumber(bbox *TBox, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.same_tbox_tnumber(bbox._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SameTemporalTemporal wraps MEOS C function same_temporal_temporal.
func SameTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.same_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SameTemporalTstzspan wraps MEOS C function same_temporal_tstzspan.
func SameTemporalTstzspan(temp *Temporal, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.same_temporal_tstzspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SameTemporalTstzspanset wraps MEOS C function same_temporal_tstzspanset.
func SameTemporalTstzspanset(temp *Temporal, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.same_temporal_tstzspanset(temp._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SameTnumberNumspan wraps MEOS C function same_tnumber_numspan.
func SameTnumberNumspan(temp *Temporal, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.same_tnumber_numspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SameTnumberTBOX wraps MEOS C function same_tnumber_tbox.
func SameTnumberTBOX(temp *Temporal, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.same_tnumber_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SameTnumberTnumber wraps MEOS C function same_tnumber_tnumber.
func SameTnumberTnumber(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.same_tnumber_tnumber(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SameTstzspanTemporal wraps MEOS C function same_tstzspan_temporal.
func SameTstzspanTemporal(s *Span, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.same_tstzspan_temporal(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// SameTstzspansetTemporal wraps MEOS C function same_tstzspanset_temporal.
func SameTstzspansetTemporal(ss *SpanSet, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.same_tstzspanset_temporal(ss._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterTBOXTnumber wraps MEOS C function after_tbox_tnumber.
func AfterTBOXTnumber(bbox *TBox, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_tbox_tnumber(bbox._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterTemporalTstzspan wraps MEOS C function after_temporal_tstzspan.
func AfterTemporalTstzspan(temp *Temporal, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_temporal_tstzspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterTemporalTstzspanset wraps MEOS C function after_temporal_tstzspanset.
func AfterTemporalTstzspanset(temp *Temporal, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_temporal_tstzspanset(temp._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterTemporalTemporal wraps MEOS C function after_temporal_temporal.
func AfterTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterTnumberTBOX wraps MEOS C function after_tnumber_tbox.
func AfterTnumberTBOX(temp *Temporal, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_tnumber_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterTnumberTnumber wraps MEOS C function after_tnumber_tnumber.
func AfterTnumberTnumber(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_tnumber_tnumber(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterTstzspanTemporal wraps MEOS C function after_tstzspan_temporal.
func AfterTstzspanTemporal(s *Span, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_tstzspan_temporal(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// AfterTstzspansetTemporal wraps MEOS C function after_tstzspanset_temporal.
func AfterTstzspansetTemporal(ss *SpanSet, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.after_tstzspanset_temporal(ss._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeTBOXTnumber wraps MEOS C function before_tbox_tnumber.
func BeforeTBOXTnumber(bbox *TBox, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_tbox_tnumber(bbox._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeTemporalTstzspan wraps MEOS C function before_temporal_tstzspan.
func BeforeTemporalTstzspan(temp *Temporal, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_temporal_tstzspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeTemporalTstzspanset wraps MEOS C function before_temporal_tstzspanset.
func BeforeTemporalTstzspanset(temp *Temporal, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_temporal_tstzspanset(temp._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeTemporalTemporal wraps MEOS C function before_temporal_temporal.
func BeforeTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeTnumberTBOX wraps MEOS C function before_tnumber_tbox.
func BeforeTnumberTBOX(temp *Temporal, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_tnumber_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeTnumberTnumber wraps MEOS C function before_tnumber_tnumber.
func BeforeTnumberTnumber(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_tnumber_tnumber(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeTstzspanTemporal wraps MEOS C function before_tstzspan_temporal.
func BeforeTstzspanTemporal(s *Span, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_tstzspan_temporal(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// BeforeTstzspansetTemporal wraps MEOS C function before_tstzspanset_temporal.
func BeforeTstzspansetTemporal(ss *SpanSet, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.before_tstzspanset_temporal(ss._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftTBOXTnumber wraps MEOS C function left_tbox_tnumber.
func LeftTBOXTnumber(bbox *TBox, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_tbox_tnumber(bbox._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftNumspanTnumber wraps MEOS C function left_numspan_tnumber.
func LeftNumspanTnumber(s *Span, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_numspan_tnumber(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftTnumberNumspan wraps MEOS C function left_tnumber_numspan.
func LeftTnumberNumspan(temp *Temporal, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_tnumber_numspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftTnumberTBOX wraps MEOS C function left_tnumber_tbox.
func LeftTnumberTBOX(temp *Temporal, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_tnumber_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// LeftTnumberTnumber wraps MEOS C function left_tnumber_tnumber.
func LeftTnumberTnumber(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.left_tnumber_tnumber(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterTBOXTnumber wraps MEOS C function overafter_tbox_tnumber.
func OverafterTBOXTnumber(bbox *TBox, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_tbox_tnumber(bbox._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterTemporalTstzspan wraps MEOS C function overafter_temporal_tstzspan.
func OverafterTemporalTstzspan(temp *Temporal, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_temporal_tstzspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterTemporalTstzspanset wraps MEOS C function overafter_temporal_tstzspanset.
func OverafterTemporalTstzspanset(temp *Temporal, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_temporal_tstzspanset(temp._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterTemporalTemporal wraps MEOS C function overafter_temporal_temporal.
func OverafterTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterTnumberTBOX wraps MEOS C function overafter_tnumber_tbox.
func OverafterTnumberTBOX(temp *Temporal, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_tnumber_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterTnumberTnumber wraps MEOS C function overafter_tnumber_tnumber.
func OverafterTnumberTnumber(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_tnumber_tnumber(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterTstzspanTemporal wraps MEOS C function overafter_tstzspan_temporal.
func OverafterTstzspanTemporal(s *Span, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_tstzspan_temporal(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverafterTstzspansetTemporal wraps MEOS C function overafter_tstzspanset_temporal.
func OverafterTstzspansetTemporal(ss *SpanSet, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overafter_tstzspanset_temporal(ss._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeTBOXTnumber wraps MEOS C function overbefore_tbox_tnumber.
func OverbeforeTBOXTnumber(bbox *TBox, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_tbox_tnumber(bbox._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeTemporalTstzspan wraps MEOS C function overbefore_temporal_tstzspan.
func OverbeforeTemporalTstzspan(temp *Temporal, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_temporal_tstzspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeTemporalTstzspanset wraps MEOS C function overbefore_temporal_tstzspanset.
func OverbeforeTemporalTstzspanset(temp *Temporal, ss *SpanSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_temporal_tstzspanset(temp._inner, ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeTemporalTemporal wraps MEOS C function overbefore_temporal_temporal.
func OverbeforeTemporalTemporal(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_temporal_temporal(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeTnumberTBOX wraps MEOS C function overbefore_tnumber_tbox.
func OverbeforeTnumberTBOX(temp *Temporal, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_tnumber_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeTnumberTnumber wraps MEOS C function overbefore_tnumber_tnumber.
func OverbeforeTnumberTnumber(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_tnumber_tnumber(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeTstzspanTemporal wraps MEOS C function overbefore_tstzspan_temporal.
func OverbeforeTstzspanTemporal(s *Span, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_tstzspan_temporal(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverbeforeTstzspansetTemporal wraps MEOS C function overbefore_tstzspanset_temporal.
func OverbeforeTstzspansetTemporal(ss *SpanSet, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overbefore_tstzspanset_temporal(ss._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftNumspanTnumber wraps MEOS C function overleft_numspan_tnumber.
func OverleftNumspanTnumber(s *Span, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_numspan_tnumber(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftTBOXTnumber wraps MEOS C function overleft_tbox_tnumber.
func OverleftTBOXTnumber(bbox *TBox, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_tbox_tnumber(bbox._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftTnumberNumspan wraps MEOS C function overleft_tnumber_numspan.
func OverleftTnumberNumspan(temp *Temporal, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_tnumber_numspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftTnumberTBOX wraps MEOS C function overleft_tnumber_tbox.
func OverleftTnumberTBOX(temp *Temporal, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_tnumber_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverleftTnumberTnumber wraps MEOS C function overleft_tnumber_tnumber.
func OverleftTnumberTnumber(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overleft_tnumber_tnumber(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightNumspanTnumber wraps MEOS C function overright_numspan_tnumber.
func OverrightNumspanTnumber(s *Span, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_numspan_tnumber(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightTBOXTnumber wraps MEOS C function overright_tbox_tnumber.
func OverrightTBOXTnumber(bbox *TBox, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_tbox_tnumber(bbox._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightTnumberNumspan wraps MEOS C function overright_tnumber_numspan.
func OverrightTnumberNumspan(temp *Temporal, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_tnumber_numspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightTnumberTBOX wraps MEOS C function overright_tnumber_tbox.
func OverrightTnumberTBOX(temp *Temporal, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_tnumber_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// OverrightTnumberTnumber wraps MEOS C function overright_tnumber_tnumber.
func OverrightTnumberTnumber(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.overright_tnumber_tnumber(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightNumspanTnumber wraps MEOS C function right_numspan_tnumber.
func RightNumspanTnumber(s *Span, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_numspan_tnumber(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightTBOXTnumber wraps MEOS C function right_tbox_tnumber.
func RightTBOXTnumber(bbox *TBox, temp *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_tbox_tnumber(bbox._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightTnumberNumspan wraps MEOS C function right_tnumber_numspan.
func RightTnumberNumspan(temp *Temporal, s *Span) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_tnumber_numspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightTnumberTBOX wraps MEOS C function right_tnumber_tbox.
func RightTnumberTBOX(temp *Temporal, bbox *TBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_tnumber_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// RightTnumberTnumber wraps MEOS C function right_tnumber_tnumber.
func RightTnumberTnumber(temp1 *Temporal, temp2 *Temporal) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.right_tnumber_tnumber(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TandBoolTbool wraps MEOS C function tand_bool_tbool.
func TandBoolTbool(b bool, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tand_bool_tbool(C.bool(b), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TandTboolBool wraps MEOS C function tand_tbool_bool.
func TandTboolBool(temp *Temporal, b bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tand_tbool_bool(temp._inner, C.bool(b))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TandTboolTbool wraps MEOS C function tand_tbool_tbool.
func TandTboolTbool(temp1 *Temporal, temp2 *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tand_tbool_tbool(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TboolWhenTrue wraps MEOS C function tbool_when_true.
func TboolWhenTrue(temp *Temporal) (_r0 *SpanSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tbool_when_true(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SpanSet{_inner: _cret}, nil
}

// TnotTbool wraps MEOS C function tnot_tbool.
func TnotTbool(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tnot_tbool(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TorBoolTbool wraps MEOS C function tor_bool_tbool.
func TorBoolTbool(b bool, temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tor_bool_tbool(C.bool(b), temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TorTboolBool wraps MEOS C function tor_tbool_bool.
func TorTboolBool(temp *Temporal, b bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tor_tbool_bool(temp._inner, C.bool(b))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TorTboolTbool wraps MEOS C function tor_tbool_tbool.
func TorTboolTbool(temp1 *Temporal, temp2 *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tor_tbool_tbool(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// AddFloatTfloat wraps MEOS C function add_float_tfloat.
func AddFloatTfloat(d float64, tnumber *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.add_float_tfloat(C.double(d), tnumber._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// AddIntTint wraps MEOS C function add_int_tint.
func AddIntTint(i int32, tnumber *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.add_int_tint(C.int32_t(i), tnumber._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// AddTfloatFloat wraps MEOS C function add_tfloat_float.
func AddTfloatFloat(tnumber *Temporal, d float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.add_tfloat_float(tnumber._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// AddTintInt wraps MEOS C function add_tint_int.
func AddTintInt(tnumber *Temporal, i int32) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.add_tint_int(tnumber._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// AddBigintTbigint wraps MEOS C function add_bigint_tbigint.
func AddBigintTbigint(i int64, tnumber *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.add_bigint_tbigint(C.int64_t(i), tnumber._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// AddTbigintBigint wraps MEOS C function add_tbigint_bigint.
func AddTbigintBigint(tnumber *Temporal, i int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.add_tbigint_bigint(tnumber._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// AddTnumberTnumber wraps MEOS C function add_tnumber_tnumber.
func AddTnumberTnumber(tnumber1 *Temporal, tnumber2 *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.add_tnumber_tnumber(tnumber1._inner, tnumber2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// DivFloatTfloat wraps MEOS C function div_float_tfloat.
func DivFloatTfloat(d float64, tnumber *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.div_float_tfloat(C.double(d), tnumber._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// DivIntTint wraps MEOS C function div_int_tint.
func DivIntTint(i int32, tnumber *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.div_int_tint(C.int32_t(i), tnumber._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// DivTfloatFloat wraps MEOS C function div_tfloat_float.
func DivTfloatFloat(tnumber *Temporal, d float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.div_tfloat_float(tnumber._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// DivTintInt wraps MEOS C function div_tint_int.
func DivTintInt(tnumber *Temporal, i int32) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.div_tint_int(tnumber._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// DivBigintTbigint wraps MEOS C function div_bigint_tbigint.
func DivBigintTbigint(i int64, tnumber *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.div_bigint_tbigint(C.int64_t(i), tnumber._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// DivTbigintBigint wraps MEOS C function div_tbigint_bigint.
func DivTbigintBigint(tnumber *Temporal, i int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.div_tbigint_bigint(tnumber._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// DivTnumberTnumber wraps MEOS C function div_tnumber_tnumber.
func DivTnumberTnumber(tnumber1 *Temporal, tnumber2 *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.div_tnumber_tnumber(tnumber1._inner, tnumber2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// MulFloatTfloat wraps MEOS C function mul_float_tfloat.
func MulFloatTfloat(d float64, tnumber *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.mul_float_tfloat(C.double(d), tnumber._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// MulIntTint wraps MEOS C function mul_int_tint.
func MulIntTint(i int32, tnumber *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.mul_int_tint(C.int32_t(i), tnumber._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// MulTfloatFloat wraps MEOS C function mul_tfloat_float.
func MulTfloatFloat(tnumber *Temporal, d float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.mul_tfloat_float(tnumber._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// MulTintInt wraps MEOS C function mul_tint_int.
func MulTintInt(tnumber *Temporal, i int32) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.mul_tint_int(tnumber._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// MulBigintTbigint wraps MEOS C function mul_bigint_tbigint.
func MulBigintTbigint(i int64, tnumber *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.mul_bigint_tbigint(C.int64_t(i), tnumber._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// MulTbigintBigint wraps MEOS C function mul_tbigint_bigint.
func MulTbigintBigint(tnumber *Temporal, i int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.mul_tbigint_bigint(tnumber._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// MulTnumberTnumber wraps MEOS C function mul_tnumber_tnumber.
func MulTnumberTnumber(tnumber1 *Temporal, tnumber2 *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.mul_tnumber_tnumber(tnumber1._inner, tnumber2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// SubFloatTfloat wraps MEOS C function sub_float_tfloat.
func SubFloatTfloat(d float64, tnumber *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.sub_float_tfloat(C.double(d), tnumber._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// SubIntTint wraps MEOS C function sub_int_tint.
func SubIntTint(i int32, tnumber *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.sub_int_tint(C.int32_t(i), tnumber._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// SubTfloatFloat wraps MEOS C function sub_tfloat_float.
func SubTfloatFloat(tnumber *Temporal, d float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.sub_tfloat_float(tnumber._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// SubTintInt wraps MEOS C function sub_tint_int.
func SubTintInt(tnumber *Temporal, i int32) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.sub_tint_int(tnumber._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// SubBigintTbigint wraps MEOS C function sub_bigint_tbigint.
func SubBigintTbigint(i int64, tnumber *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.sub_bigint_tbigint(C.int64_t(i), tnumber._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// SubTbigintBigint wraps MEOS C function sub_tbigint_bigint.
func SubTbigintBigint(tnumber *Temporal, i int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.sub_tbigint_bigint(tnumber._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// SubTnumberTnumber wraps MEOS C function sub_tnumber_tnumber.
func SubTnumberTnumber(tnumber1 *Temporal, tnumber2 *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.sub_tnumber_tnumber(tnumber1._inner, tnumber2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalDerivative wraps MEOS C function temporal_derivative.
func TemporalDerivative(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_derivative(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatExp wraps MEOS C function tfloat_exp.
func TfloatExp(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_exp(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatLn wraps MEOS C function tfloat_ln.
func TfloatLn(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_ln(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatLog10 wraps MEOS C function tfloat_log10.
func TfloatLog10(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_log10(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatSin wraps MEOS C function tfloat_sin.
func TfloatSin(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_sin(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatCos wraps MEOS C function tfloat_cos.
func TfloatCos(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_cos(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TfloatTan wraps MEOS C function tfloat_tan.
func TfloatTan(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_tan(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TnumberAbs wraps MEOS C function tnumber_abs.
func TnumberAbs(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_abs(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TnumberTrend wraps MEOS C function tnumber_trend.
func TnumberTrend(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_trend(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// FloatAngularDifference wraps MEOS C function float_angular_difference.
func FloatAngularDifference(degrees1 float64, degrees2 float64) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.float_angular_difference(C.double(degrees1), C.double(degrees2))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TnumberAngularDifference wraps MEOS C function tnumber_angular_difference.
func TnumberAngularDifference(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_angular_difference(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TnumberDeltaValue wraps MEOS C function tnumber_delta_value.
func TnumberDeltaValue(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_delta_value(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TextcatTextTtext wraps MEOS C function textcat_text_ttext.
func TextcatTextTtext(txt string, temp *Temporal) (_r0 *Temporal, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.textcat_text_ttext(_c_txt, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TextcatTtextText wraps MEOS C function textcat_ttext_text.
func TextcatTtextText(temp *Temporal, txt string) (_r0 *Temporal, _err error) {
	_c_txt := cText(txt)
	defer C.free(unsafe.Pointer(_c_txt))
	C.meos_errno_reset()
	_cret := C.textcat_ttext_text(temp._inner, _c_txt)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TextcatTtextTtext wraps MEOS C function textcat_ttext_ttext.
func TextcatTtextTtext(temp1 *Temporal, temp2 *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.textcat_ttext_ttext(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TtextInitcap wraps MEOS C function ttext_initcap.
func TtextInitcap(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.ttext_initcap(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TtextUpper wraps MEOS C function ttext_upper.
func TtextUpper(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.ttext_upper(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TtextLower wraps MEOS C function ttext_lower.
func TtextLower(temp *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.ttext_lower(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TdistanceTbigintBigint wraps MEOS C function tdistance_tbigint_bigint.
func TdistanceTbigintBigint(temp *Temporal, i int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tdistance_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TdistanceTfloatFloat wraps MEOS C function tdistance_tfloat_float.
func TdistanceTfloatFloat(temp *Temporal, d float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tdistance_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TdistanceTintInt wraps MEOS C function tdistance_tint_int.
func TdistanceTintInt(temp *Temporal, i int) (_r0 *Temporal, _err error) {
	var _n_i int32
	if _n_i, _err = Int32Of(i, "TdistanceTintInt(i)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tdistance_tint_int(temp._inner, C.int(_n_i))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TdistanceTnumberTnumber wraps MEOS C function tdistance_tnumber_tnumber.
func TdistanceTnumberTnumber(temp1 *Temporal, temp2 *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tdistance_tnumber_tnumber(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// DistanceTstzspanTemporal wraps MEOS C function distance_tstzspan_temporal.
func DistanceTstzspanTemporal(s *Span, temp *Temporal) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_tstzspan_temporal(s._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// DistanceTstzspansetTemporal wraps MEOS C function distance_tstzspanset_temporal.
func DistanceTstzspansetTemporal(ss *SpanSet, temp *Temporal) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_tstzspanset_temporal(ss._inner, temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// DistanceTstzspanTBOX wraps MEOS C function distance_tstzspan_tbox.
func DistanceTstzspanTBOX(s *Span, bbox *TBox) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_tstzspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// DistanceTstzspansetTBOX wraps MEOS C function distance_tstzspanset_tbox.
func DistanceTstzspansetTBOX(ss *SpanSet, bbox *TBox) (_r0 *Interval, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_tstzspanset_tbox(ss._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Interval{_inner: _cret}, nil
}

// NadBigintspanTBOX wraps MEOS C function nad_bigintspan_tbox.
func NadBigintspanTBOX(s *Span, bbox *TBox) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_bigintspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// NadTBOXTBOX wraps MEOS C function nad_tbox_tbox.
func NadTBOXTBOX(box1 *TBox, box2 *TBox) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_tbox_tbox(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// NadFloatspanTBOX wraps MEOS C function nad_floatspan_tbox.
func NadFloatspanTBOX(s *Span, bbox *TBox) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_floatspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// NadIntspanTBOX wraps MEOS C function nad_intspan_tbox.
func NadIntspanTBOX(s *Span, bbox *TBox) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_intspan_tbox(s._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// NadTfloatFloat wraps MEOS C function nad_tfloat_float.
func NadTfloatFloat(temp *Temporal, d float64) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_tfloat_float(temp._inner, C.double(d))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// NadTfloatFloatspan wraps MEOS C function nad_tfloat_floatspan.
func NadTfloatFloatspan(temp *Temporal, s *Span) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_tfloat_floatspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// NadTfloatTfloat wraps MEOS C function nad_tfloat_tfloat.
func NadTfloatTfloat(temp1 *Temporal, temp2 *Temporal) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_tfloat_tfloat(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// NadTfloatTBOX wraps MEOS C function nad_tfloat_tbox.
func NadTfloatTBOX(temp *Temporal, bbox *TBox) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_tfloat_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// NadTbigintBigint wraps MEOS C function nad_tbigint_bigint.
func NadTbigintBigint(temp *Temporal, i int64) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_tbigint_bigint(temp._inner, C.int64_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// NadTbigintBigintspan wraps MEOS C function nad_tbigint_bigintspan.
func NadTbigintBigintspan(temp *Temporal, s *Span) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_tbigint_bigintspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// NadTbigintTBOX wraps MEOS C function nad_tbigint_tbox.
func NadTbigintTBOX(temp *Temporal, bbox *TBox) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_tbigint_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// NadTbigintTbigint wraps MEOS C function nad_tbigint_tbigint.
func NadTbigintTbigint(temp1 *Temporal, temp2 *Temporal) (_r0 int64, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_tbigint_tbigint(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int64(_cret), nil
}

// NadTintInt wraps MEOS C function nad_tint_int.
func NadTintInt(temp *Temporal, i int32) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_tint_int(temp._inner, C.int32_t(i))
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// NadTintIntspan wraps MEOS C function nad_tint_intspan.
func NadTintIntspan(temp *Temporal, s *Span) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_tint_intspan(temp._inner, s._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// NadTintTBOX wraps MEOS C function nad_tint_tbox.
func NadTintTBOX(temp *Temporal, bbox *TBox) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_tint_tbox(temp._inner, bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// NadTintTint wraps MEOS C function nad_tint_tint.
func NadTintTint(temp1 *Temporal, temp2 *Temporal) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.nad_tint_tint(temp1._inner, temp2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// SkiplistFree wraps MEOS C function skiplist_free.
func SkiplistFree(list *SkipList) (_err error) {
	C.meos_errno_reset()
	C.skiplist_free(list.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// TaggstateDeserialize wraps MEOS C function taggstate_deserialize.
func TaggstateDeserialize(bytes unsafe.Pointer, size uint) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.taggstate_deserialize((*C.uint8_t)(unsafe.Pointer(bytes)), C.size_t(size))
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TaggstateSerialize wraps MEOS C function taggstate_serialize.
func TaggstateSerialize(state *SkipList, size_out unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.taggstate_serialize(state._inner, (*C.size_t)(unsafe.Pointer(size_out)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TbigintTmaxTransfn wraps MEOS C function tbigint_tmax_transfn.
func TbigintTmaxTransfn(state *SkipList, temp *Temporal) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_tmax_transfn(state.Inner(), temp.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TbigintTminTransfn wraps MEOS C function tbigint_tmin_transfn.
func TbigintTminTransfn(state *SkipList, temp *Temporal) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_tmin_transfn(state.Inner(), temp.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TbigintTsumTransfn wraps MEOS C function tbigint_tsum_transfn.
func TbigintTsumTransfn(state *SkipList, temp *Temporal) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_tsum_transfn(state.Inner(), temp.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TbigintWmaxTransfn wraps MEOS C function tbigint_wmax_transfn.
func TbigintWmaxTransfn(state *SkipList, temp *Temporal, interv *Interval) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_wmax_transfn(state.Inner(), temp.Inner(), interv._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TbigintWminTransfn wraps MEOS C function tbigint_wmin_transfn.
func TbigintWminTransfn(state *SkipList, temp *Temporal, interv *Interval) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_wmin_transfn(state.Inner(), temp.Inner(), interv._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TbigintWsumTransfn wraps MEOS C function tbigint_wsum_transfn.
func TbigintWsumTransfn(state *SkipList, temp *Temporal, interv *Interval) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_wsum_transfn(state.Inner(), temp.Inner(), interv._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TboolTandTransfn wraps MEOS C function tbool_tand_transfn.
func TboolTandTransfn(state *SkipList, temp *Temporal) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tbool_tand_transfn(state.Inner(), temp.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TboolTandCombinefn wraps MEOS C function tbool_tand_combinefn.
func TboolTandCombinefn(state1 *SkipList, state2 *SkipList) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tbool_tand_combinefn(state1._inner, state2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TboolTorTransfn wraps MEOS C function tbool_tor_transfn.
func TboolTorTransfn(state *SkipList, temp *Temporal) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tbool_tor_transfn(state.Inner(), temp.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TboolTorCombinefn wraps MEOS C function tbool_tor_combinefn.
func TboolTorCombinefn(state1 *SkipList, state2 *SkipList) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tbool_tor_combinefn(state1._inner, state2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TemporalAppTinstTransfn wraps MEOS C function temporal_app_tinst_transfn.
func TemporalAppTinstTransfn(state *Temporal, inst *TInstant, interp InterpType, maxdist float64, maxt *Interval) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_app_tinst_transfn(state.Inner(), inst._inner, C.interpType(interp), C.double(maxdist), maxt.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalAppTseqTransfn wraps MEOS C function temporal_app_tseq_transfn.
func TemporalAppTseqTransfn(state *Temporal, seq *TSequence) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_app_tseq_transfn(state.Inner(), seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalAppendFinalfn wraps MEOS C function temporal_append_finalfn.
func TemporalAppendFinalfn(state *Temporal) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_append_finalfn(state.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalExtentTransfn wraps MEOS C function temporal_extent_transfn.
func TemporalExtentTransfn(state *Span, temp *Temporal) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_extent_transfn(state.Inner(), temp.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TemporalTaggFinalfn wraps MEOS C function temporal_tagg_finalfn.
func TemporalTaggFinalfn(state *SkipList) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_tagg_finalfn(state.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalTcountTransfn wraps MEOS C function temporal_tcount_transfn.
func TemporalTcountTransfn(state *SkipList, temp *Temporal) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_tcount_transfn(state.Inner(), temp.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TemporalTcountCombinefn wraps MEOS C function temporal_tcount_combinefn.
func TemporalTcountCombinefn(state1 *SkipList, state2 *SkipList) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_tcount_combinefn(state1._inner, state2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TemporalTmaxCombinefn wraps MEOS C function temporal_tmax_combinefn.
func TemporalTmaxCombinefn(state1 *SkipList, state2 *SkipList) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_tmax_combinefn(state1._inner, state2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TemporalTminCombinefn wraps MEOS C function temporal_tmin_combinefn.
func TemporalTminCombinefn(state1 *SkipList, state2 *SkipList) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_tmin_combinefn(state1._inner, state2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TemporalWcountTransfn wraps MEOS C function temporal_wcount_transfn.
func TemporalWcountTransfn(state *SkipList, temp *Temporal, interv *Interval) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_wcount_transfn(state.Inner(), temp.Inner(), interv._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TemporalToTaggstate wraps MEOS C function temporal_to_taggstate.
func TemporalToTaggstate(temp *Temporal) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_to_taggstate(temp._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TfloatTmaxTransfn wraps MEOS C function tfloat_tmax_transfn.
func TfloatTmaxTransfn(state *SkipList, temp *Temporal) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_tmax_transfn(state.Inner(), temp.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TfloatTminTransfn wraps MEOS C function tfloat_tmin_transfn.
func TfloatTminTransfn(state *SkipList, temp *Temporal) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_tmin_transfn(state.Inner(), temp.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TfloatTsumTransfn wraps MEOS C function tfloat_tsum_transfn.
func TfloatTsumTransfn(state *SkipList, temp *Temporal) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_tsum_transfn(state.Inner(), temp.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TfloatWmaxTransfn wraps MEOS C function tfloat_wmax_transfn.
func TfloatWmaxTransfn(state *SkipList, temp *Temporal, interv *Interval) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_wmax_transfn(state.Inner(), temp.Inner(), interv._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TfloatWminTransfn wraps MEOS C function tfloat_wmin_transfn.
func TfloatWminTransfn(state *SkipList, temp *Temporal, interv *Interval) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_wmin_transfn(state.Inner(), temp.Inner(), interv._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TfloatWsumTransfn wraps MEOS C function tfloat_wsum_transfn.
func TfloatWsumTransfn(state *SkipList, temp *Temporal, interv *Interval) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_wsum_transfn(state.Inner(), temp.Inner(), interv._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TimestamptzTcountTransfn wraps MEOS C function timestamptz_tcount_transfn.
func TimestamptzTcountTransfn(state *SkipList, t int64) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.timestamptz_tcount_transfn(state.Inner(), C.TimestampTz(t))
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TintTmaxTransfn wraps MEOS C function tint_tmax_transfn.
func TintTmaxTransfn(state *SkipList, temp *Temporal) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_tmax_transfn(state.Inner(), temp.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TintTminTransfn wraps MEOS C function tint_tmin_transfn.
func TintTminTransfn(state *SkipList, temp *Temporal) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_tmin_transfn(state.Inner(), temp.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TintTsumTransfn wraps MEOS C function tint_tsum_transfn.
func TintTsumTransfn(state *SkipList, temp *Temporal) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_tsum_transfn(state.Inner(), temp.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TintWmaxTransfn wraps MEOS C function tint_wmax_transfn.
func TintWmaxTransfn(state *SkipList, temp *Temporal, interv *Interval) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_wmax_transfn(state.Inner(), temp.Inner(), interv._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TintWminTransfn wraps MEOS C function tint_wmin_transfn.
func TintWminTransfn(state *SkipList, temp *Temporal, interv *Interval) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_wmin_transfn(state.Inner(), temp.Inner(), interv._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TintWsumTransfn wraps MEOS C function tint_wsum_transfn.
func TintWsumTransfn(state *SkipList, temp *Temporal, interv *Interval) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_wsum_transfn(state.Inner(), temp.Inner(), interv._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TBOXExtentTransfn wraps MEOS C function tbox_extent_transfn.
func TBOXExtentTransfn(state *TBox, bbox *TBox) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_extent_transfn(state.Inner(), bbox.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberExtentTransfn wraps MEOS C function tnumber_extent_transfn.
func TnumberExtentTransfn(state *TBox, temp *Temporal) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_extent_transfn(state.Inner(), temp.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TnumberTavgFinalfn wraps MEOS C function tnumber_tavg_finalfn.
func TnumberTavgFinalfn(state *SkipList) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_tavg_finalfn(state.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TnumberTavgTransfn wraps MEOS C function tnumber_tavg_transfn.
func TnumberTavgTransfn(state *SkipList, temp *Temporal) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_tavg_transfn(state.Inner(), temp.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TnumberTavgCombinefn wraps MEOS C function tnumber_tavg_combinefn.
func TnumberTavgCombinefn(state1 *SkipList, state2 *SkipList) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_tavg_combinefn(state1._inner, state2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TnumberTsumCombinefn wraps MEOS C function tnumber_tsum_combinefn.
func TnumberTsumCombinefn(state1 *SkipList, state2 *SkipList) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_tsum_combinefn(state1._inner, state2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TnumberWavgTransfn wraps MEOS C function tnumber_wavg_transfn.
func TnumberWavgTransfn(state *SkipList, temp *Temporal, interv *Interval) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tnumber_wavg_transfn(state.Inner(), temp.Inner(), interv._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TstzsetTcountTransfn wraps MEOS C function tstzset_tcount_transfn.
func TstzsetTcountTransfn(state *SkipList, s *Set) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzset_tcount_transfn(state.Inner(), s.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TstzspanTcountTransfn wraps MEOS C function tstzspan_tcount_transfn.
func TstzspanTcountTransfn(state *SkipList, s *Span) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspan_tcount_transfn(state.Inner(), s.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TstzspansetTcountTransfn wraps MEOS C function tstzspanset_tcount_transfn.
func TstzspansetTcountTransfn(state *SkipList, ss *SpanSet) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.tstzspanset_tcount_transfn(state.Inner(), ss.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TemporalMergeTransfn wraps MEOS C function temporal_merge_transfn.
func TemporalMergeTransfn(state *SkipList, temp *Temporal) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_merge_transfn(state.Inner(), temp.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TemporalMergeCombinefn wraps MEOS C function temporal_merge_combinefn.
func TemporalMergeCombinefn(state1 *SkipList, state2 *SkipList) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_merge_combinefn(state1._inner, state2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TtextTmaxTransfn wraps MEOS C function ttext_tmax_transfn.
func TtextTmaxTransfn(state *SkipList, temp *Temporal) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.ttext_tmax_transfn(state.Inner(), temp.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TtextTminTransfn wraps MEOS C function ttext_tmin_transfn.
func TtextTminTransfn(state *SkipList, temp *Temporal) (_r0 *SkipList, _err error) {
	C.meos_errno_reset()
	_cret := C.ttext_tmin_transfn(state.Inner(), temp.Inner())
	if _err = meosError(); _err != nil {
		return
	}
	return &SkipList{_inner: _cret}, nil
}

// TemporalDouglasPeuckerSimplify wraps MEOS C function temporal_douglas_peucker_simplify.
func TemporalDouglasPeuckerSimplify(temp *Temporal, dist float64, syncdist bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_douglas_peucker_simplify(temp._inner, C.double(dist), C.bool(syncdist))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalMaxDistSimplify wraps MEOS C function temporal_max_dist_simplify.
func TemporalMaxDistSimplify(temp *Temporal, dist float64, syncdist bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_max_dist_simplify(temp._inner, C.double(dist), C.bool(syncdist))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalMinDistSimplify wraps MEOS C function temporal_min_dist_simplify.
func TemporalMinDistSimplify(temp *Temporal, dist float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_min_dist_simplify(temp._inner, C.double(dist))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalMinTimeDeltaSimplify wraps MEOS C function temporal_min_time_delta_simplify.
func TemporalMinTimeDeltaSimplify(temp *Temporal, mint *Interval) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_min_time_delta_simplify(temp._inner, mint._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalTprecision wraps MEOS C function temporal_tprecision.
func TemporalTprecision(temp *Temporal, duration *Interval, torigin int64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_tprecision(temp._inner, duration._inner, C.TimestampTz(torigin))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalTsample wraps MEOS C function temporal_tsample.
func TemporalTsample(temp *Temporal, duration *Interval, torigin int64, interp InterpType) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_tsample(temp._inner, duration._inner, C.TimestampTz(torigin), C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalDynTimeWarpDistance wraps MEOS C function temporal_dyn_time_warp_distance.
func TemporalDynTimeWarpDistance(temp1 *Temporal, temp2 *Temporal, spheroid bool) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_dyn_time_warp_distance(temp1._inner, temp2._inner, C.bool(spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TemporalDynTimeWarpPath wraps MEOS C function temporal_dyn_time_warp_path.
func TemporalDynTimeWarpPath(temp1 *Temporal, temp2 *Temporal, spheroid bool, count unsafe.Pointer) (_r0 *Match, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_dyn_time_warp_path(temp1._inner, temp2._inner, C.bool(spheroid), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Match{_inner: _cret}, nil
}

// TemporalFrechetDistance wraps MEOS C function temporal_frechet_distance.
func TemporalFrechetDistance(temp1 *Temporal, temp2 *Temporal, spheroid bool) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_frechet_distance(temp1._inner, temp2._inner, C.bool(spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TemporalFrechetDistancePath wraps MEOS C function temporal_frechet_distance_path.
func TemporalFrechetDistancePath(temp1 *Temporal, temp2 *Temporal, spheroid bool, count unsafe.Pointer) (_r0 *Match, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_frechet_distance_path(temp1._inner, temp2._inner, C.bool(spheroid), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Match{_inner: _cret}, nil
}

// TemporalHausdorffDistance wraps MEOS C function temporal_hausdorff_distance.
func TemporalHausdorffDistance(temp1 *Temporal, temp2 *Temporal, spheroid bool) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_hausdorff_distance(temp1._inner, temp2._inner, C.bool(spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TemporalAverageHausdorffDistance wraps MEOS C function temporal_average_hausdorff_distance.
func TemporalAverageHausdorffDistance(temp1 *Temporal, temp2 *Temporal, spheroid bool) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_average_hausdorff_distance(temp1._inner, temp2._inner, C.bool(spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TemporalLcssDistance wraps MEOS C function temporal_lcss_distance.
func TemporalLcssDistance(temp1 *Temporal, temp2 *Temporal, epsilon float64, spheroid bool) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_lcss_distance(temp1._inner, temp2._inner, C.double(epsilon), C.bool(spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TemporalExtendedKalmanFilter wraps MEOS C function temporal_extended_kalman_filter.
func TemporalExtendedKalmanFilter(temp *Temporal, gate float64, q float64, variance float64, to_drop bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_extended_kalman_filter(temp._inner, C.double(gate), C.double(q), C.double(variance), C.bool(to_drop))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalReachabilityFilter wraps MEOS C function temporal_reachability_filter.
func TemporalReachabilityFilter(temp *Temporal, maxspeed float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_reachability_filter(temp._inner, C.double(maxspeed))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TemporalReachabilityFilterTransfn wraps MEOS C function temporal_reachability_filter_transfn.
func TemporalReachabilityFilterTransfn(state unsafe.Pointer, inst *TInstant, maxspeed float64) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_reachability_filter_transfn((*C.struct_ReachabilityState)(unsafe.Pointer(state)), inst._inner, C.double(maxspeed))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TemporalReachabilityFilterFinalfn wraps MEOS C function temporal_reachability_filter_finalfn.
func TemporalReachabilityFilterFinalfn(state unsafe.Pointer) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_reachability_filter_finalfn((*C.struct_ReachabilityState)(unsafe.Pointer(state)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// ReachabilitystateInstants wraps MEOS C function reachabilitystate_instants.
func ReachabilitystateInstants(state unsafe.Pointer, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.reachabilitystate_instants((*C.struct_ReachabilityState)(unsafe.Pointer(state)), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// ReachabilitystateClose wraps MEOS C function reachabilitystate_close.
func ReachabilitystateClose(state unsafe.Pointer, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.reachabilitystate_close((*C.struct_ReachabilityState)(unsafe.Pointer(state)), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// ReachabilitystateFree wraps MEOS C function reachabilitystate_free.
func ReachabilitystateFree(state unsafe.Pointer) (_err error) {
	C.meos_errno_reset()
	C.reachabilitystate_free((*C.struct_ReachabilityState)(unsafe.Pointer(state)))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// ReachabilitystateKept wraps MEOS C function reachabilitystate_kept.
func ReachabilitystateKept(state unsafe.Pointer) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.reachabilitystate_kept((*C.struct_ReachabilityState)(unsafe.Pointer(state)))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// ReachabilitystateReports wraps MEOS C function reachabilitystate_reports.
func ReachabilitystateReports(state unsafe.Pointer) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.reachabilitystate_reports((*C.struct_ReachabilityState)(unsafe.Pointer(state)))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// ReachabilitystateUnreachable wraps MEOS C function reachabilitystate_unreachable.
func ReachabilitystateUnreachable(state unsafe.Pointer) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.reachabilitystate_unreachable((*C.struct_ReachabilityState)(unsafe.Pointer(state)))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// ReachabilitystateDeserialize wraps MEOS C function reachabilitystate_deserialize.
func ReachabilitystateDeserialize(bytes unsafe.Pointer, size uint) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.reachabilitystate_deserialize((*C.uint8_t)(unsafe.Pointer(bytes)), C.size_t(size))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// ReachabilitystateSerialize wraps MEOS C function reachabilitystate_serialize.
func ReachabilitystateSerialize(state unsafe.Pointer, size_out unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.reachabilitystate_serialize((*C.struct_ReachabilityState)(unsafe.Pointer(state)), (*C.size_t)(unsafe.Pointer(size_out)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TemporalTimeBins wraps MEOS C function temporal_time_bins.
func TemporalTimeBins(temp *Temporal, duration *Interval, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_time_bins(temp._inner, duration._inner, C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TemporalTimeSplit wraps MEOS C function temporal_time_split.
func TemporalTimeSplit(temp *Temporal, duration *Interval, torigin int64, border_inc bool, bins unsafe.Pointer, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.temporal_time_split(temp._inner, duration._inner, C.TimestampTz(torigin), C.bool(border_inc), (**C.TimestampTz)(unsafe.Pointer(bins)), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TbigintTimeBoxes wraps MEOS C function tbigint_time_boxes.
func TbigintTimeBoxes(temp *Temporal, duration *Interval, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_time_boxes(temp._inner, duration._inner, C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TbigintValueBins wraps MEOS C function tbigint_value_bins.
func TbigintValueBins(temp *Temporal, vsize int64, vorigin int64, border_inc bool, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_value_bins(temp._inner, C.int64_t(vsize), C.int64_t(vorigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TbigintValueBoxes wraps MEOS C function tbigint_value_boxes.
func TbigintValueBoxes(temp *Temporal, vsize int64, vorigin int64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_value_boxes(temp._inner, C.int64_t(vsize), C.int64_t(vorigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TbigintValueSplit wraps MEOS C function tbigint_value_split.
func TbigintValueSplit(temp *Temporal, vsize int64, vorigin int64, border_inc bool, bins unsafe.Pointer, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_value_split(temp._inner, C.int64_t(vsize), C.int64_t(vorigin), C.bool(border_inc), (**C.int64_t)(unsafe.Pointer(bins)), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TbigintValueTimeBoxes wraps MEOS C function tbigint_value_time_boxes.
func TbigintValueTimeBoxes(temp *Temporal, vsize int64, duration *Interval, vorigin int64, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_value_time_boxes(temp._inner, C.int64_t(vsize), duration._inner, C.int64_t(vorigin), C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TbigintValueTimeSplit wraps MEOS C function tbigint_value_time_split.
func TbigintValueTimeSplit(temp *Temporal, vsize int64, duration *Interval, vorigin int64, torigin int64, border_inc bool, value_bins unsafe.Pointer, time_bins unsafe.Pointer, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigint_value_time_split(temp._inner, C.int64_t(vsize), duration._inner, C.int64_t(vorigin), C.TimestampTz(torigin), C.bool(border_inc), (**C.int64_t)(unsafe.Pointer(value_bins)), (**C.TimestampTz)(unsafe.Pointer(time_bins)), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TbigintboxTimeTiles wraps MEOS C function tbigintbox_time_tiles.
func TbigintboxTimeTiles(bbox *TBox, duration *Interval, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigintbox_time_tiles(bbox._inner, duration._inner, C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TbigintboxValueTiles wraps MEOS C function tbigintbox_value_tiles.
func TbigintboxValueTiles(bbox *TBox, vsize int64, vorigin int64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigintbox_value_tiles(bbox._inner, C.int64_t(vsize), C.int64_t(vorigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TbigintboxValueTimeTiles wraps MEOS C function tbigintbox_value_time_tiles.
func TbigintboxValueTimeTiles(bbox *TBox, vsize int64, duration *Interval, vorigin int64, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbigintbox_value_time_tiles(bbox._inner, C.int64_t(vsize), duration._inner, C.int64_t(vorigin), C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXGetTimeTile wraps MEOS C function tbox_get_time_tile.
func TBOXGetTimeTile(t int64, duration *Interval, torigin int64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_get_time_tile(C.TimestampTz(t), duration._inner, C.TimestampTz(torigin))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXGetValueTile wraps MEOS C function tbox_get_value_tile.
func TBOXGetValueTile(value float64, vsize float64, vorigin float64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_get_value_tile(C.double(value), C.double(vsize), C.double(vorigin))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXGetValueTimeTile wraps MEOS C function tbox_get_value_time_tile.
func TBOXGetValueTimeTile(value float64, t int64, vsize float64, duration *Interval, vorigin float64, torigin int64) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_get_value_time_tile(C.double(value), C.TimestampTz(t), C.double(vsize), duration._inner, C.double(vorigin), C.TimestampTz(torigin))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TBOXTimeTiles wraps MEOS C function tbox_time_tiles.
func TBOXTimeTiles(bbox *TBox, duration *Interval, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tbox_time_tiles(bbox._inner, duration._inner, C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TfloatTimeBoxes wraps MEOS C function tfloat_time_boxes.
func TfloatTimeBoxes(temp *Temporal, duration *Interval, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_time_boxes(temp._inner, duration._inner, C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TfloatValueBins wraps MEOS C function tfloat_value_bins.
func TfloatValueBins(temp *Temporal, vsize float64, vorigin float64, border_inc bool, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_value_bins(temp._inner, C.double(vsize), C.double(vorigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TfloatValueBoxes wraps MEOS C function tfloat_value_boxes.
func TfloatValueBoxes(temp *Temporal, vsize float64, vorigin float64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_value_boxes(temp._inner, C.double(vsize), C.double(vorigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TfloatValueSplit wraps MEOS C function tfloat_value_split.
func TfloatValueSplit(temp *Temporal, vsize float64, vorigin float64, border_inc bool, bins unsafe.Pointer, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_value_split(temp._inner, C.double(vsize), C.double(vorigin), C.bool(border_inc), (**C.double)(unsafe.Pointer(bins)), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TfloatValueTimeBoxes wraps MEOS C function tfloat_value_time_boxes.
func TfloatValueTimeBoxes(temp *Temporal, vsize float64, duration *Interval, vorigin float64, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_value_time_boxes(temp._inner, C.double(vsize), duration._inner, C.double(vorigin), C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TfloatValueTimeSplit wraps MEOS C function tfloat_value_time_split.
func TfloatValueTimeSplit(temp *Temporal, vsize float64, duration *Interval, vorigin float64, torigin int64, border_inc bool, value_bins unsafe.Pointer, time_bins unsafe.Pointer, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloat_value_time_split(temp._inner, C.double(vsize), duration._inner, C.double(vorigin), C.TimestampTz(torigin), C.bool(border_inc), (**C.double)(unsafe.Pointer(value_bins)), (**C.TimestampTz)(unsafe.Pointer(time_bins)), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TfloatboxTimeTiles wraps MEOS C function tfloatbox_time_tiles.
func TfloatboxTimeTiles(bbox *TBox, duration *Interval, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloatbox_time_tiles(bbox._inner, duration._inner, C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TfloatboxValueTiles wraps MEOS C function tfloatbox_value_tiles.
func TfloatboxValueTiles(bbox *TBox, vsize float64, vorigin float64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloatbox_value_tiles(bbox._inner, C.double(vsize), C.double(vorigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TfloatboxValueTimeTiles wraps MEOS C function tfloatbox_value_time_tiles.
func TfloatboxValueTimeTiles(bbox *TBox, vsize float64, duration *Interval, vorigin float64, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tfloatbox_value_time_tiles(bbox._inner, C.double(vsize), duration._inner, C.double(vorigin), C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TintTimeBoxes wraps MEOS C function tint_time_boxes.
func TintTimeBoxes(temp *Temporal, duration *Interval, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_time_boxes(temp._inner, duration._inner, C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TintValueBins wraps MEOS C function tint_value_bins.
func TintValueBins(temp *Temporal, vsize int32, vorigin int32, border_inc bool, count unsafe.Pointer) (_r0 *Span, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_value_bins(temp._inner, C.int32_t(vsize), C.int32_t(vorigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &Span{_inner: _cret}, nil
}

// TintValueBoxes wraps MEOS C function tint_value_boxes.
func TintValueBoxes(temp *Temporal, vsize int32, vorigin int32, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_value_boxes(temp._inner, C.int32_t(vsize), C.int32_t(vorigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TintValueSplit wraps MEOS C function tint_value_split.
func TintValueSplit(temp *Temporal, vsize int32, vorigin int32, border_inc bool, bins unsafe.Pointer, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_value_split(temp._inner, C.int32_t(vsize), C.int32_t(vorigin), C.bool(border_inc), (**C.int32_t)(unsafe.Pointer(bins)), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TintValueTimeBoxes wraps MEOS C function tint_value_time_boxes.
func TintValueTimeBoxes(temp *Temporal, vsize int32, duration *Interval, vorigin int32, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_value_time_boxes(temp._inner, C.int32_t(vsize), duration._inner, C.int32_t(vorigin), C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TintValueTimeSplit wraps MEOS C function tint_value_time_split.
func TintValueTimeSplit(temp *Temporal, vsize int32, duration *Interval, vorigin int32, torigin int64, border_inc bool, value_bins unsafe.Pointer, time_bins unsafe.Pointer, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tint_value_time_split(temp._inner, C.int32_t(vsize), duration._inner, C.int32_t(vorigin), C.TimestampTz(torigin), C.bool(border_inc), (**C.int32_t)(unsafe.Pointer(value_bins)), (**C.TimestampTz)(unsafe.Pointer(time_bins)), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TintboxTimeTiles wraps MEOS C function tintbox_time_tiles.
func TintboxTimeTiles(bbox *TBox, duration *Interval, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tintbox_time_tiles(bbox._inner, duration._inner, C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TintboxValueTiles wraps MEOS C function tintbox_value_tiles.
func TintboxValueTiles(bbox *TBox, vsize int, vorigin int, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	var _n_vsize int32
	if _n_vsize, _err = Int32Of(vsize, "TintboxValueTiles(vsize)"); _err != nil {
		return
	}
	var _n_vorigin int32
	if _n_vorigin, _err = Int32Of(vorigin, "TintboxValueTiles(vorigin)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tintbox_value_tiles(bbox._inner, C.int(_n_vsize), C.int(_n_vorigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}

// TintboxValueTimeTiles wraps MEOS C function tintbox_value_time_tiles.
func TintboxValueTimeTiles(bbox *TBox, vsize int, duration *Interval, vorigin int, torigin int64, border_inc bool, count unsafe.Pointer) (_r0 *TBox, _err error) {
	var _n_vsize int32
	if _n_vsize, _err = Int32Of(vsize, "TintboxValueTimeTiles(vsize)"); _err != nil {
		return
	}
	var _n_vorigin int32
	if _n_vorigin, _err = Int32Of(vorigin, "TintboxValueTimeTiles(vorigin)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tintbox_value_time_tiles(bbox._inner, C.int(_n_vsize), duration._inner, C.int(_n_vorigin), C.TimestampTz(torigin), C.bool(border_inc), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &TBox{_inner: _cret}, nil
}
