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
	"fmt"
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
	defer C.free(p)
	out := make([]byte, n)
	copy(out, unsafe.Slice((*byte)(p), n))
	return out
}

// Free releases a value MEOS allocated with the C allocator's free, the call
// #TakeBytes defers on the buffer it copies: the object layer's handle calls it
// when the value it owns is released or collected, for a class whose object
// model states no release of its own.
func Free(p unsafe.Pointer) {
	C.free(p)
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

// MeosError reports that the MEOS call behind a wrapper failed, carrying the
// error code MEOS recorded for it.
type MeosError struct {
	Code int
}

func (e *MeosError) Error() string {
	return fmt.Sprintf("meos: error %d", e.Code)
}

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
// else, on every thread that calls MEOS: the default handler ends the
// process, and meos_initialize resets the handler per thread.
func meosError() error {
	if code := int(C.meos_errno()); code != 0 {
		C.meos_errno_reset()
		return &MeosError{Code: code}
	}
	return nil
}

// TakeIntArray copies the n elements of C type int of the array a MEOS
// function answered at p into a Go slice and frees MEOS's array, as
// #TakeBytes copies a byte buffer. A nil array answers nil.
func TakeIntArray(p unsafe.Pointer, n int32) []int {
	if p == nil {
		return nil
	}
	defer C.free(p)
	elems := unsafe.Slice((*C.int)(p), int(n))
	out := make([]int, len(elems))
	for i, e := range elems {
		out[i] = int(e)
	}
	return out
}

// TakeInt64TArray copies the n elements of C type int64_t of the array a MEOS
// function answered at p into a Go slice and frees MEOS's array, as
// #TakeBytes copies a byte buffer. A nil array answers nil.
func TakeInt64TArray(p unsafe.Pointer, n int32) []int64 {
	if p == nil {
		return nil
	}
	defer C.free(p)
	elems := unsafe.Slice((*C.int64_t)(p), int(n))
	out := make([]int64, len(elems))
	for i, e := range elems {
		out[i] = int64(e)
	}
	return out
}

// TakeSpanArray copies each of the n elements of C type Span of the array
// a MEOS function answered at p into a block of its own, which the pointer
// answered addresses, and frees MEOS's array, as #TakeBytes copies a byte
// buffer. A nil array answers nil.
func TakeSpanArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.free(p)
	size := C.size_t(C.sizeof_Span)
	out := make([]unsafe.Pointer, n)
	for i := range out {
		out[i] = C.malloc(size)
		C.memcpy(out[i], unsafe.Add(p, uintptr(i)*uintptr(size)), size)
	}
	return out
}

// TakePointerArray copies the n pointers of the array a MEOS function answered at
// p into a Go slice and frees MEOS's array, as #TakeBytes copies a byte buffer; the
// values the pointers address are not copied. A nil array answers nil.
func TakePointerArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.free(p)
	return append([]unsafe.Pointer(nil), unsafe.Slice((*unsafe.Pointer)(p), int(n))...)
}

// TakeDateADTArray copies the n elements of C type DateADT of the array a MEOS
// function answered at p into a Go slice and frees MEOS's array, as
// #TakeBytes copies a byte buffer. A nil array answers nil.
func TakeDateADTArray(p unsafe.Pointer, n int32) []int32 {
	if p == nil {
		return nil
	}
	defer C.free(p)
	elems := unsafe.Slice((*C.DateADT)(p), int(n))
	out := make([]int32, len(elems))
	for i, e := range elems {
		out[i] = int32(e)
	}
	return out
}

// TakeDoubleArray copies the n elements of C type double of the array a MEOS
// function answered at p into a Go slice and frees MEOS's array, as
// #TakeBytes copies a byte buffer. A nil array answers nil.
func TakeDoubleArray(p unsafe.Pointer, n int32) []float64 {
	if p == nil {
		return nil
	}
	defer C.free(p)
	elems := unsafe.Slice((*C.double)(p), int(n))
	out := make([]float64, len(elems))
	for i, e := range elems {
		out[i] = float64(e)
	}
	return out
}

// TakeUint32TArray copies the n elements of C type uint32_t of the array a MEOS
// function answered at p into a Go slice and frees MEOS's array, as
// #TakeBytes copies a byte buffer. A nil array answers nil.
func TakeUint32TArray(p unsafe.Pointer, n int32) []uint32 {
	if p == nil {
		return nil
	}
	defer C.free(p)
	elems := unsafe.Slice((*C.uint32_t)(p), int(n))
	out := make([]uint32, len(elems))
	for i, e := range elems {
		out[i] = uint32(e)
	}
	return out
}

// TakeSTBoxArray copies each of the n elements of C type STBox of the array
// a MEOS function answered at p into a block of its own, which the pointer
// answered addresses, and frees MEOS's array, as #TakeBytes copies a byte
// buffer. A nil array answers nil.
func TakeSTBoxArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.free(p)
	size := C.size_t(C.sizeof_STBox)
	out := make([]unsafe.Pointer, n)
	for i := range out {
		out[i] = C.malloc(size)
		C.memcpy(out[i], unsafe.Add(p, uintptr(i)*uintptr(size)), size)
	}
	return out
}

// TakeGeoPoseFrameArray copies each of the n elements of C type GeoPoseFrame of the array
// a MEOS function answered at p into a block of its own, which the pointer
// answered addresses, and frees MEOS's array, as #TakeBytes copies a byte
// buffer. A nil array answers nil.
func TakeGeoPoseFrameArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.free(p)
	size := C.size_t(C.sizeof_GeoPoseFrame)
	out := make([]unsafe.Pointer, n)
	for i := range out {
		out[i] = C.malloc(size)
		C.memcpy(out[i], unsafe.Add(p, uintptr(i)*uintptr(size)), size)
	}
	return out
}

// TakeUint64TArray copies the n elements of C type uint64_t of the array a MEOS
// function answered at p into a Go slice and frees MEOS's array, as
// #TakeBytes copies a byte buffer. A nil array answers nil.
func TakeUint64TArray(p unsafe.Pointer, n int32) []uint64 {
	if p == nil {
		return nil
	}
	defer C.free(p)
	elems := unsafe.Slice((*C.uint64_t)(p), int(n))
	out := make([]uint64, len(elems))
	for i, e := range elems {
		out[i] = uint64(e)
	}
	return out
}

// TakeInt32TArray copies the n elements of C type int32_t of the array a MEOS
// function answered at p into a Go slice and frees MEOS's array, as
// #TakeBytes copies a byte buffer. A nil array answers nil.
func TakeInt32TArray(p unsafe.Pointer, n int32) []int32 {
	if p == nil {
		return nil
	}
	defer C.free(p)
	elems := unsafe.Slice((*C.int32_t)(p), int(n))
	out := make([]int32, len(elems))
	for i, e := range elems {
		out[i] = int32(e)
	}
	return out
}

// TakeBoolArray copies the n elements of C type bool of the array a MEOS
// function answered at p into a Go slice and frees MEOS's array, as
// #TakeBytes copies a byte buffer. A nil array answers nil.
func TakeBoolArray(p unsafe.Pointer, n int32) []bool {
	if p == nil {
		return nil
	}
	defer C.free(p)
	elems := unsafe.Slice((*C.bool)(p), int(n))
	out := make([]bool, len(elems))
	for i, e := range elems {
		out[i] = bool(e)
	}
	return out
}

// TakeGeomValArray copies each of the n elements of C type GeomVal of the array
// a MEOS function answered at p into a block of its own, which the pointer
// answered addresses, and frees MEOS's array, as #TakeBytes copies a byte
// buffer. A nil array answers nil.
func TakeGeomValArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.free(p)
	size := C.size_t(C.sizeof_GeomVal)
	out := make([]unsafe.Pointer, n)
	for i := range out {
		out[i] = C.malloc(size)
		C.memcpy(out[i], unsafe.Add(p, uintptr(i)*uintptr(size)), size)
	}
	return out
}

// TakePixelArray copies each of the n elements of C type Pixel of the array
// a MEOS function answered at p into a block of its own, which the pointer
// answered addresses, and frees MEOS's array, as #TakeBytes copies a byte
// buffer. A nil array answers nil.
func TakePixelArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.free(p)
	size := C.size_t(C.sizeof_Pixel)
	out := make([]unsafe.Pointer, n)
	for i := range out {
		out[i] = C.malloc(size)
		C.memcpy(out[i], unsafe.Add(p, uintptr(i)*uintptr(size)), size)
	}
	return out
}

// TakeValueCountArray copies each of the n elements of C type ValueCount of the array
// a MEOS function answered at p into a block of its own, which the pointer
// answered addresses, and frees MEOS's array, as #TakeBytes copies a byte
// buffer. A nil array answers nil.
func TakeValueCountArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.free(p)
	size := C.size_t(C.sizeof_ValueCount)
	out := make([]unsafe.Pointer, n)
	for i := range out {
		out[i] = C.malloc(size)
		C.memcpy(out[i], unsafe.Add(p, uintptr(i)*uintptr(size)), size)
	}
	return out
}

// TakeDatumArray copies the n elements of C type Datum of the array a MEOS
// function answered at p into a Go slice and frees MEOS's array, as
// #TakeBytes copies a byte buffer. A nil array answers nil.
func TakeDatumArray(p unsafe.Pointer, n int32) []uintptr {
	if p == nil {
		return nil
	}
	defer C.free(p)
	elems := unsafe.Slice((*C.Datum)(p), int(n))
	out := make([]uintptr, len(elems))
	for i, e := range elems {
		out[i] = uintptr(e)
	}
	return out
}

// TakeTBoxArray copies each of the n elements of C type TBox of the array
// a MEOS function answered at p into a block of its own, which the pointer
// answered addresses, and frees MEOS's array, as #TakeBytes copies a byte
// buffer. A nil array answers nil.
func TakeTBoxArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.free(p)
	size := C.size_t(C.sizeof_TBox)
	out := make([]unsafe.Pointer, n)
	for i := range out {
		out[i] = C.malloc(size)
		C.memcpy(out[i], unsafe.Add(p, uintptr(i)*uintptr(size)), size)
	}
	return out
}

// TakeMatchArray copies each of the n elements of C type Match of the array
// a MEOS function answered at p into a block of its own, which the pointer
// answered addresses, and frees MEOS's array, as #TakeBytes copies a byte
// buffer. A nil array answers nil.
func TakeMatchArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.free(p)
	size := C.size_t(C.sizeof_Match)
	out := make([]unsafe.Pointer, n)
	for i := range out {
		out[i] = C.malloc(size)
		C.memcpy(out[i], unsafe.Add(p, uintptr(i)*uintptr(size)), size)
	}
	return out
}

// TakeTimestampTzArray copies the n elements of C type TimestampTz of the array a MEOS
// function answered at p into a Go slice and frees MEOS's array, as
// #TakeBytes copies a byte buffer. A nil array answers nil.
func TakeTimestampTzArray(p unsafe.Pointer, n int32) []int64 {
	if p == nil {
		return nil
	}
	defer C.free(p)
	elems := unsafe.Slice((*C.TimestampTz)(p), int(n))
	out := make([]int64, len(elems))
	for i, e := range elems {
		out[i] = int64(e)
	}
	return out
}

// TakeTPCBoxArray copies each of the n elements of C type TPCBox of the array
// a MEOS function answered at p into a block of its own, which the pointer
// answered addresses, and frees MEOS's array, as #TakeBytes copies a byte
// buffer. A nil array answers nil.
func TakeTPCBoxArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.free(p)
	size := C.size_t(C.sizeof_TPCBox)
	out := make([]unsafe.Pointer, n)
	for i := range out {
		out[i] = C.malloc(size)
		C.memcpy(out[i], unsafe.Add(p, uintptr(i)*uintptr(size)), size)
	}
	return out
}
