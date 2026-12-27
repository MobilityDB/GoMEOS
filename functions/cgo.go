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

// MeosException reports that the MEOS call behind a wrapper failed, carrying the
// error code MEOS recorded for it. Each code has a type of its own under it.
type MeosException struct {
	Code int
}

func (e *MeosException) Error() string {
	return fmt.Sprintf("meos: error %d", e.Code)
}

// MeosInternalErrorException reports MEOS_ERR_INTERNAL_ERROR: Unspecified internal error.
type MeosInternalErrorException struct {
	MeosException
}

func (e *MeosInternalErrorException) Unwrap() error {
	return &e.MeosException
}

// MeosInternalTypeErrorException reports MEOS_ERR_INTERNAL_TYPE_ERROR: Internal type error.
type MeosInternalTypeErrorException struct {
	MeosException
}

func (e *MeosInternalTypeErrorException) Unwrap() error {
	return &e.MeosException
}

// MeosValueOutOfRangeException reports MEOS_ERR_VALUE_OUT_OF_RANGE: Numeric value out of range.
type MeosValueOutOfRangeException struct {
	MeosException
}

func (e *MeosValueOutOfRangeException) Unwrap() error {
	return &e.MeosException
}

// MeosDivisionByZeroException reports MEOS_ERR_DIVISION_BY_ZERO: Internal division by zero error.
type MeosDivisionByZeroException struct {
	MeosException
}

func (e *MeosDivisionByZeroException) Unwrap() error {
	return &e.MeosException
}

// MeosMemoryAllocErrorException reports MEOS_ERR_MEMORY_ALLOC_ERROR: Internal malloc error.
type MeosMemoryAllocErrorException struct {
	MeosException
}

func (e *MeosMemoryAllocErrorException) Unwrap() error {
	return &e.MeosException
}

// MeosAggregationErrorException reports MEOS_ERR_AGGREGATION_ERROR: Internal aggregation error.
type MeosAggregationErrorException struct {
	MeosException
}

func (e *MeosAggregationErrorException) Unwrap() error {
	return &e.MeosException
}

// MeosDirectoryErrorException reports MEOS_ERR_DIRECTORY_ERROR: Internal directory error.
type MeosDirectoryErrorException struct {
	MeosException
}

func (e *MeosDirectoryErrorException) Unwrap() error {
	return &e.MeosException
}

// MeosFileErrorException reports MEOS_ERR_FILE_ERROR: Internal file error.
type MeosFileErrorException struct {
	MeosException
}

func (e *MeosFileErrorException) Unwrap() error {
	return &e.MeosException
}

// MeosOutOfMemoryException reports MEOS_ERR_OUT_OF_MEMORY: Out of memory error.
type MeosOutOfMemoryException struct {
	MeosException
}

func (e *MeosOutOfMemoryException) Unwrap() error {
	return &e.MeosException
}

// MeosInvalidArgException reports MEOS_ERR_INVALID_ARG: Invalid argument.
type MeosInvalidArgException struct {
	MeosException
}

func (e *MeosInvalidArgException) Unwrap() error {
	return &e.MeosException
}

// MeosInvalidArgTypeException reports MEOS_ERR_INVALID_ARG_TYPE: Invalid argument type.
type MeosInvalidArgTypeException struct {
	MeosException
}

func (e *MeosInvalidArgTypeException) Unwrap() error {
	return &e.MeosException
}

// MeosInvalidArgValueException reports MEOS_ERR_INVALID_ARG_VALUE: Invalid argument value.
type MeosInvalidArgValueException struct {
	MeosException
}

func (e *MeosInvalidArgValueException) Unwrap() error {
	return &e.MeosException
}

// MeosFeatureNotSupportedException reports MEOS_ERR_FEATURE_NOT_SUPPORTED: Feature not currently supported.
type MeosFeatureNotSupportedException struct {
	MeosException
}

func (e *MeosFeatureNotSupportedException) Unwrap() error {
	return &e.MeosException
}

// MeosIndeterminateCollationException reports MEOS_ERR_INDETERMINATE_COLLATION: Indeterminate collation.
type MeosIndeterminateCollationException struct {
	MeosException
}

func (e *MeosIndeterminateCollationException) Unwrap() error {
	return &e.MeosException
}

// MeosSyntaxErrorException reports MEOS_ERR_SYNTAX_ERROR: Syntax error.
type MeosSyntaxErrorException struct {
	MeosException
}

func (e *MeosSyntaxErrorException) Unwrap() error {
	return &e.MeosException
}

// MeosNullResultException reports MEOS_ERR_NULL_RESULT: Operation returned null.
type MeosNullResultException struct {
	MeosException
}

func (e *MeosNullResultException) Unwrap() error {
	return &e.MeosException
}

// MeosMFJSONInputException reports MEOS_ERR_MFJSON_INPUT: MFJSON input error.
type MeosMFJSONInputException struct {
	MeosException
}

func (e *MeosMFJSONInputException) Unwrap() error {
	return &e.MeosException
}

// MeosMFJSONOutputException reports MEOS_ERR_MFJSON_OUTPUT: MFJSON output error.
type MeosMFJSONOutputException struct {
	MeosException
}

func (e *MeosMFJSONOutputException) Unwrap() error {
	return &e.MeosException
}

// MeosTextInputException reports MEOS_ERR_TEXT_INPUT: Text input error.
type MeosTextInputException struct {
	MeosException
}

func (e *MeosTextInputException) Unwrap() error {
	return &e.MeosException
}

// MeosTextOutputException reports MEOS_ERR_TEXT_OUTPUT: Text output error.
type MeosTextOutputException struct {
	MeosException
}

func (e *MeosTextOutputException) Unwrap() error {
	return &e.MeosException
}

// MeosWKBInputException reports MEOS_ERR_WKB_INPUT: WKB input error.
type MeosWKBInputException struct {
	MeosException
}

func (e *MeosWKBInputException) Unwrap() error {
	return &e.MeosException
}

// MeosWKBOutputException reports MEOS_ERR_WKB_OUTPUT: WKB output error.
type MeosWKBOutputException struct {
	MeosException
}

func (e *MeosWKBOutputException) Unwrap() error {
	return &e.MeosException
}

// MeosGeoJSONInputException reports MEOS_ERR_GEOJSON_INPUT: GEOJSON input error.
type MeosGeoJSONInputException struct {
	MeosException
}

func (e *MeosGeoJSONInputException) Unwrap() error {
	return &e.MeosException
}

// MeosGeoJSONOutputException reports MEOS_ERR_GEOJSON_OUTPUT: GEOJSON output error.
type MeosGeoJSONOutputException struct {
	MeosException
}

func (e *MeosGeoJSONOutputException) Unwrap() error {
	return &e.MeosException
}

// MeosInvalidRegularExpressionException reports MEOS_ERR_INVALID_REGULAR_EXPRESSION: Regular expression error.
type MeosInvalidRegularExpressionException struct {
	MeosException
}

func (e *MeosInvalidRegularExpressionException) Unwrap() error {
	return &e.MeosException
}

// MeosDatetimeOutOfRangeException reports MEOS_ERR_DATETIME_OUT_OF_RANGE: Date or time value out of range.
type MeosDatetimeOutOfRangeException struct {
	MeosException
}

func (e *MeosDatetimeOutOfRangeException) Unwrap() error {
	return &e.MeosException
}

// MeosNonNumericSQLJSONItemException reports MEOS_ERR_NON_NUMERIC_SQL_JSON_ITEM: Non-numeric SQL/JSON item.
type MeosNonNumericSQLJSONItemException struct {
	MeosException
}

func (e *MeosNonNumericSQLJSONItemException) Unwrap() error {
	return &e.MeosException
}

// MeosInvalidArgumentForSQLJSONDatetimeFunctionException reports MEOS_ERR_INVALID_ARGUMENT_FOR_SQL_JSON_DATETIME_FUNCTION: Invalid argument for an SQL/JSON datetime function.
type MeosInvalidArgumentForSQLJSONDatetimeFunctionException struct {
	MeosException
}

func (e *MeosInvalidArgumentForSQLJSONDatetimeFunctionException) Unwrap() error {
	return &e.MeosException
}

// MeosMoreThanOneSQLJSONItemException reports MEOS_ERR_MORE_THAN_ONE_SQL_JSON_ITEM: More than one SQL/JSON item.
type MeosMoreThanOneSQLJSONItemException struct {
	MeosException
}

func (e *MeosMoreThanOneSQLJSONItemException) Unwrap() error {
	return &e.MeosException
}

// MeosSingletonSQLJSONItemRequiredException reports MEOS_ERR_SINGLETON_SQL_JSON_ITEM_REQUIRED: Singleton SQL/JSON item required.
type MeosSingletonSQLJSONItemRequiredException struct {
	MeosException
}

func (e *MeosSingletonSQLJSONItemRequiredException) Unwrap() error {
	return &e.MeosException
}

// MeosSQLJSONArrayNotFoundException reports MEOS_ERR_SQL_JSON_ARRAY_NOT_FOUND: SQL/JSON array not found.
type MeosSQLJSONArrayNotFoundException struct {
	MeosException
}

func (e *MeosSQLJSONArrayNotFoundException) Unwrap() error {
	return &e.MeosException
}

// MeosInvalidSQLJSONSubscriptException reports MEOS_ERR_INVALID_SQL_JSON_SUBSCRIPT: Invalid SQL/JSON subscript.
type MeosInvalidSQLJSONSubscriptException struct {
	MeosException
}

func (e *MeosInvalidSQLJSONSubscriptException) Unwrap() error {
	return &e.MeosException
}

// MeosSQLJSONObjectNotFoundException reports MEOS_ERR_SQL_JSON_OBJECT_NOT_FOUND: SQL/JSON object not found.
type MeosSQLJSONObjectNotFoundException struct {
	MeosException
}

func (e *MeosSQLJSONObjectNotFoundException) Unwrap() error {
	return &e.MeosException
}

// MeosSQLJSONMemberNotFoundException reports MEOS_ERR_SQL_JSON_MEMBER_NOT_FOUND: SQL/JSON member not found.
type MeosSQLJSONMemberNotFoundException struct {
	MeosException
}

func (e *MeosSQLJSONMemberNotFoundException) Unwrap() error {
	return &e.MeosException
}

// MeosSQLJSONNumberNotFoundException reports MEOS_ERR_SQL_JSON_NUMBER_NOT_FOUND: SQL/JSON number not found.
type MeosSQLJSONNumberNotFoundException struct {
	MeosException
}

func (e *MeosSQLJSONNumberNotFoundException) Unwrap() error {
	return &e.MeosException
}

// MeosDuplicateJSONObjectKeyValueException reports MEOS_ERR_DUPLICATE_JSON_OBJECT_KEY_VALUE: Duplicate JSON object key value.
type MeosDuplicateJSONObjectKeyValueException struct {
	MeosException
}

func (e *MeosDuplicateJSONObjectKeyValueException) Unwrap() error {
	return &e.MeosException
}

// MeosUndefinedObjectException reports MEOS_ERR_UNDEFINED_OBJECT: Undefined object.
type MeosUndefinedObjectException struct {
	MeosException
}

func (e *MeosUndefinedObjectException) Unwrap() error {
	return &e.MeosException
}

// newMeosException answers the error of the type of a MEOS error code.
func newMeosException(code int) error {
	switch code {
	case 1:
		return &MeosInternalErrorException{MeosException{Code: code}}
	case 2:
		return &MeosInternalTypeErrorException{MeosException{Code: code}}
	case 3:
		return &MeosValueOutOfRangeException{MeosException{Code: code}}
	case 4:
		return &MeosDivisionByZeroException{MeosException{Code: code}}
	case 5:
		return &MeosMemoryAllocErrorException{MeosException{Code: code}}
	case 6:
		return &MeosAggregationErrorException{MeosException{Code: code}}
	case 7:
		return &MeosDirectoryErrorException{MeosException{Code: code}}
	case 8:
		return &MeosFileErrorException{MeosException{Code: code}}
	case 9:
		return &MeosOutOfMemoryException{MeosException{Code: code}}
	case 10:
		return &MeosInvalidArgException{MeosException{Code: code}}
	case 11:
		return &MeosInvalidArgTypeException{MeosException{Code: code}}
	case 12:
		return &MeosInvalidArgValueException{MeosException{Code: code}}
	case 13:
		return &MeosFeatureNotSupportedException{MeosException{Code: code}}
	case 14:
		return &MeosIndeterminateCollationException{MeosException{Code: code}}
	case 15:
		return &MeosSyntaxErrorException{MeosException{Code: code}}
	case 16:
		return &MeosNullResultException{MeosException{Code: code}}
	case 20:
		return &MeosMFJSONInputException{MeosException{Code: code}}
	case 21:
		return &MeosMFJSONOutputException{MeosException{Code: code}}
	case 22:
		return &MeosTextInputException{MeosException{Code: code}}
	case 23:
		return &MeosTextOutputException{MeosException{Code: code}}
	case 24:
		return &MeosWKBInputException{MeosException{Code: code}}
	case 25:
		return &MeosWKBOutputException{MeosException{Code: code}}
	case 26:
		return &MeosGeoJSONInputException{MeosException{Code: code}}
	case 27:
		return &MeosGeoJSONOutputException{MeosException{Code: code}}
	case 29:
		return &MeosInvalidRegularExpressionException{MeosException{Code: code}}
	case 30:
		return &MeosDatetimeOutOfRangeException{MeosException{Code: code}}
	case 31:
		return &MeosNonNumericSQLJSONItemException{MeosException{Code: code}}
	case 32:
		return &MeosInvalidArgumentForSQLJSONDatetimeFunctionException{MeosException{Code: code}}
	case 33:
		return &MeosMoreThanOneSQLJSONItemException{MeosException{Code: code}}
	case 34:
		return &MeosSingletonSQLJSONItemRequiredException{MeosException{Code: code}}
	case 35:
		return &MeosSQLJSONArrayNotFoundException{MeosException{Code: code}}
	case 36:
		return &MeosInvalidSQLJSONSubscriptException{MeosException{Code: code}}
	case 37:
		return &MeosSQLJSONObjectNotFoundException{MeosException{Code: code}}
	case 38:
		return &MeosSQLJSONMemberNotFoundException{MeosException{Code: code}}
	case 39:
		return &MeosSQLJSONNumberNotFoundException{MeosException{Code: code}}
	case 40:
		return &MeosDuplicateJSONObjectKeyValueException{MeosException{Code: code}}
	case 41:
		return &MeosUndefinedObjectException{MeosException{Code: code}}
	}
	return &MeosException{Code: code}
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
		return newMeosException(code)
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
	defer C.meos_free(p)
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
	defer C.meos_free(p)
	elems := unsafe.Slice((*C.int64_t)(p), int(n))
	out := make([]int64, len(elems))
	for i, e := range elems {
		out[i] = int64(e)
	}
	return out
}

// TakeSpanArray copies each of the n elements of C type Span of the array
// a MEOS function answered at p into a block of its own, which MEOS allocates by span_copy and meos_free frees,
// the pointer answered addressing it, and frees MEOS's array, as #TakeBytes
// copies a byte buffer. A nil array answers nil.
func TakeSpanArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.meos_free(p)
	size := C.size_t(C.sizeof_Span)
	out := make([]unsafe.Pointer, n)
	for i := range out {
		out[i] = unsafe.Pointer(C.span_copy((*C.Span)(unsafe.Add(p, uintptr(i)*uintptr(size)))))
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
	defer C.meos_free(p)
	return append([]unsafe.Pointer(nil), unsafe.Slice((*unsafe.Pointer)(p), int(n))...)
}

// TakeDateADTArray copies the n elements of C type DateADT of the array a MEOS
// function answered at p into a Go slice and frees MEOS's array, as
// #TakeBytes copies a byte buffer. A nil array answers nil.
func TakeDateADTArray(p unsafe.Pointer, n int32) []int32 {
	if p == nil {
		return nil
	}
	defer C.meos_free(p)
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
	defer C.meos_free(p)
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
	defer C.meos_free(p)
	elems := unsafe.Slice((*C.uint32_t)(p), int(n))
	out := make([]uint32, len(elems))
	for i, e := range elems {
		out[i] = uint32(e)
	}
	return out
}

// TakeSTBoxArray copies each of the n elements of C type STBox of the array
// a MEOS function answered at p into a block of its own, which MEOS allocates by stbox_copy and meos_free frees,
// the pointer answered addressing it, and frees MEOS's array, as #TakeBytes
// copies a byte buffer. A nil array answers nil.
func TakeSTBoxArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.meos_free(p)
	size := C.size_t(C.sizeof_STBox)
	out := make([]unsafe.Pointer, n)
	for i := range out {
		out[i] = unsafe.Pointer(C.stbox_copy((*C.STBox)(unsafe.Add(p, uintptr(i)*uintptr(size)))))
	}
	return out
}

// TakeGeoPoseFrameArray copies each of the n elements of C type GeoPoseFrame of the array
// a MEOS function answered at p into a block of its own, which the C allocator allocates and Free frees,
// the pointer answered addressing it, and frees MEOS's array, as #TakeBytes
// copies a byte buffer. A nil array answers nil.
func TakeGeoPoseFrameArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.meos_free(p)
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
	defer C.meos_free(p)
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
	defer C.meos_free(p)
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
	defer C.meos_free(p)
	elems := unsafe.Slice((*C.bool)(p), int(n))
	out := make([]bool, len(elems))
	for i, e := range elems {
		out[i] = bool(e)
	}
	return out
}

// TakeGeomValArray copies each of the n elements of C type GeomVal of the array
// a MEOS function answered at p into a block of its own, which the C allocator allocates and Free frees,
// the pointer answered addressing it, and frees MEOS's array, as #TakeBytes
// copies a byte buffer. A nil array answers nil.
func TakeGeomValArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.meos_free(p)
	size := C.size_t(C.sizeof_GeomVal)
	out := make([]unsafe.Pointer, n)
	for i := range out {
		out[i] = C.malloc(size)
		C.memcpy(out[i], unsafe.Add(p, uintptr(i)*uintptr(size)), size)
	}
	return out
}

// TakePixelArray copies each of the n elements of C type Pixel of the array
// a MEOS function answered at p into a block of its own, which the C allocator allocates and Free frees,
// the pointer answered addressing it, and frees MEOS's array, as #TakeBytes
// copies a byte buffer. A nil array answers nil.
func TakePixelArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.meos_free(p)
	size := C.size_t(C.sizeof_Pixel)
	out := make([]unsafe.Pointer, n)
	for i := range out {
		out[i] = C.malloc(size)
		C.memcpy(out[i], unsafe.Add(p, uintptr(i)*uintptr(size)), size)
	}
	return out
}

// TakeValueCountArray copies each of the n elements of C type ValueCount of the array
// a MEOS function answered at p into a block of its own, which the C allocator allocates and Free frees,
// the pointer answered addressing it, and frees MEOS's array, as #TakeBytes
// copies a byte buffer. A nil array answers nil.
func TakeValueCountArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.meos_free(p)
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
	defer C.meos_free(p)
	elems := unsafe.Slice((*C.Datum)(p), int(n))
	out := make([]uintptr, len(elems))
	for i, e := range elems {
		out[i] = uintptr(e)
	}
	return out
}

// TakeTBoxArray copies each of the n elements of C type TBox of the array
// a MEOS function answered at p into a block of its own, which MEOS allocates by tbox_copy and meos_free frees,
// the pointer answered addressing it, and frees MEOS's array, as #TakeBytes
// copies a byte buffer. A nil array answers nil.
func TakeTBoxArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.meos_free(p)
	size := C.size_t(C.sizeof_TBox)
	out := make([]unsafe.Pointer, n)
	for i := range out {
		out[i] = unsafe.Pointer(C.tbox_copy((*C.TBox)(unsafe.Add(p, uintptr(i)*uintptr(size)))))
	}
	return out
}

// TakeMatchArray copies each of the n elements of C type Match of the array
// a MEOS function answered at p into a block of its own, which the C allocator allocates and Free frees,
// the pointer answered addressing it, and frees MEOS's array, as #TakeBytes
// copies a byte buffer. A nil array answers nil.
func TakeMatchArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.meos_free(p)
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
	defer C.meos_free(p)
	elems := unsafe.Slice((*C.TimestampTz)(p), int(n))
	out := make([]int64, len(elems))
	for i, e := range elems {
		out[i] = int64(e)
	}
	return out
}

// TakeTPCBoxArray copies each of the n elements of C type TPCBox of the array
// a MEOS function answered at p into a block of its own, which MEOS allocates by tpcbox_copy and meos_free frees,
// the pointer answered addressing it, and frees MEOS's array, as #TakeBytes
// copies a byte buffer. A nil array answers nil.
func TakeTPCBoxArray(p unsafe.Pointer, n int32) []unsafe.Pointer {
	if p == nil {
		return nil
	}
	defer C.meos_free(p)
	size := C.size_t(C.sizeof_TPCBox)
	out := make([]unsafe.Pointer, n)
	for i := range out {
		out[i] = unsafe.Pointer(C.tpcbox_copy((*C.TPCBox)(unsafe.Add(p, uintptr(i)*uintptr(size)))))
	}
	return out
}

// MakeSpanArray answers the C array of the elements, of C type Span, a MEOS
// function takes, and the function freeing it once the call returns, as
// #MakeTexts answers an array of texts. No element answers a nil array.
func MakeSpanArray(elems []unsafe.Pointer) (unsafe.Pointer, func()) {
	if len(elems) == 0 {
		return nil, func() {}
	}
	p := C.malloc(C.size_t(len(elems)) * C.size_t(C.sizeof_Span))
	out := unsafe.Slice((*C.Span)(p), len(elems))
	for i, e := range elems {
		out[i] = *(*C.Span)(e)
	}
	return p, func() { C.free(p) }
}

// MakeInt64TArray answers the C array of the elements, of C type int64_t, a MEOS
// function takes, and the function freeing it once the call returns, as
// #MakeTexts answers an array of texts. No element answers a nil array.
func MakeInt64TArray(elems []int64) (unsafe.Pointer, func()) {
	if len(elems) == 0 {
		return nil, func() {}
	}
	p := C.malloc(C.size_t(len(elems)) * C.size_t(C.sizeof_int64_t))
	out := unsafe.Slice((*C.int64_t)(p), len(elems))
	for i, e := range elems {
		out[i] = C.int64_t(e)
	}
	return p, func() { C.free(p) }
}

// MakeUint8TArray answers the C array of the elements, of C type uint8_t, a MEOS
// function takes, and the function freeing it once the call returns, as
// #MakeTexts answers an array of texts. No element answers a nil array.
func MakeUint8TArray(elems []uint8) (unsafe.Pointer, func()) {
	if len(elems) == 0 {
		return nil, func() {}
	}
	p := C.malloc(C.size_t(len(elems)) * C.size_t(C.sizeof_uint8_t))
	out := unsafe.Slice((*C.uint8_t)(p), len(elems))
	for i, e := range elems {
		out[i] = C.uint8_t(e)
	}
	return p, func() { C.free(p) }
}

// MakeDateADTArray answers the C array of the elements, of C type DateADT, a MEOS
// function takes, and the function freeing it once the call returns, as
// #MakeTexts answers an array of texts. No element answers a nil array.
func MakeDateADTArray(elems []int32) (unsafe.Pointer, func()) {
	if len(elems) == 0 {
		return nil, func() {}
	}
	p := C.malloc(C.size_t(len(elems)) * C.size_t(C.sizeof_DateADT))
	out := unsafe.Slice((*C.DateADT)(p), len(elems))
	for i, e := range elems {
		out[i] = C.DateADT(e)
	}
	return p, func() { C.free(p) }
}

// MakeDoubleArray answers the C array of the elements, of C type double, a MEOS
// function takes, and the function freeing it once the call returns, as
// #MakeTexts answers an array of texts. No element answers a nil array.
func MakeDoubleArray(elems []float64) (unsafe.Pointer, func()) {
	if len(elems) == 0 {
		return nil, func() {}
	}
	p := C.malloc(C.size_t(len(elems)) * C.size_t(C.sizeof_double))
	out := unsafe.Slice((*C.double)(p), len(elems))
	for i, e := range elems {
		out[i] = C.double(e)
	}
	return p, func() { C.free(p) }
}

// MakeDatumArray answers the C array of the elements, of C type Datum, a MEOS
// function takes, and the function freeing it once the call returns, as
// #MakeTexts answers an array of texts. No element answers a nil array.
func MakeDatumArray(elems []uintptr) (unsafe.Pointer, func()) {
	if len(elems) == 0 {
		return nil, func() {}
	}
	p := C.malloc(C.size_t(len(elems)) * C.size_t(C.sizeof_Datum))
	out := unsafe.Slice((*C.Datum)(p), len(elems))
	for i, e := range elems {
		out[i] = C.Datum(e)
	}
	return p, func() { C.free(p) }
}

// MakeUint64TArray answers the C array of the elements, of C type uint64_t, a MEOS
// function takes, and the function freeing it once the call returns, as
// #MakeTexts answers an array of texts. No element answers a nil array.
func MakeUint64TArray(elems []uint64) (unsafe.Pointer, func()) {
	if len(elems) == 0 {
		return nil, func() {}
	}
	p := C.malloc(C.size_t(len(elems)) * C.size_t(C.sizeof_uint64_t))
	out := unsafe.Slice((*C.uint64_t)(p), len(elems))
	for i, e := range elems {
		out[i] = C.uint64_t(e)
	}
	return p, func() { C.free(p) }
}

// MakeInt32TArray answers the C array of the elements, of C type int32_t, a MEOS
// function takes, and the function freeing it once the call returns, as
// #MakeTexts answers an array of texts. No element answers a nil array.
func MakeInt32TArray(elems []int32) (unsafe.Pointer, func()) {
	if len(elems) == 0 {
		return nil, func() {}
	}
	p := C.malloc(C.size_t(len(elems)) * C.size_t(C.sizeof_int32_t))
	out := unsafe.Slice((*C.int32_t)(p), len(elems))
	for i, e := range elems {
		out[i] = C.int32_t(e)
	}
	return p, func() { C.free(p) }
}

// PCDimensionSpec is a value of the MEOS C structure PCDimensionSpec.
type PCDimensionSpec struct {
	Name           string
	Description    *string
	Position       int32
	Interpretation string
	Scale          float64
	Offset         float64
	Active         bool
}

// MakePCDimensionSpecArray answers the C array of the values a MEOS function reads in
// place, and the function freeing it and the copies of its strings once the call
// returns, MEOS copying what it keeps. No value answers a nil array.
func MakePCDimensionSpecArray(elems []PCDimensionSpec) (unsafe.Pointer, func()) {
	if len(elems) == 0 {
		return nil, func() {}
	}
	var texts []unsafe.Pointer
	text := func(s string) *C.char {
		c := C.CString(s)
		texts = append(texts, unsafe.Pointer(c))
		return c
	}
	p := C.calloc(C.size_t(len(elems)), C.size_t(C.sizeof_PCDimensionSpec))
	out := unsafe.Slice((*C.PCDimensionSpec)(p), len(elems))
	for i, e := range elems {
		out[i].name = text(e.Name)
		if e.Description != nil {
			out[i].description = text(*e.Description)
		}
		out[i].position = C.int32_t(e.Position)
		out[i].interpretation = text(e.Interpretation)
		out[i].scale = C.double(e.Scale)
		out[i].offset = C.double(e.Offset)
		out[i].active = C.bool(e.Active)
	}
	return p, func() {
		for _, t := range texts {
			C.free(t)
		}
		C.free(p)
	}
}

// MakeNpointArray answers the C array of the elements, of C type Npoint, a MEOS
// function takes, and the function freeing it once the call returns, as
// #MakeTexts answers an array of texts. No element answers a nil array.
func MakeNpointArray(elems []unsafe.Pointer) (unsafe.Pointer, func()) {
	if len(elems) == 0 {
		return nil, func() {}
	}
	p := C.malloc(C.size_t(len(elems)) * C.size_t(C.sizeof_Npoint))
	out := unsafe.Slice((*C.Npoint)(p), len(elems))
	for i, e := range elems {
		out[i] = *(*C.Npoint)(e)
	}
	return p, func() { C.free(p) }
}

// MakeIntArray answers the C array of the elements, of C type int, a MEOS
// function takes, and the function freeing it once the call returns, as
// #MakeTexts answers an array of texts. No element answers a nil array.
func MakeIntArray(elems []int) (unsafe.Pointer, func()) {
	if len(elems) == 0 {
		return nil, func() {}
	}
	p := C.malloc(C.size_t(len(elems)) * C.size_t(C.sizeof_int))
	out := unsafe.Slice((*C.int)(p), len(elems))
	for i, e := range elems {
		out[i] = C.int(e)
	}
	return p, func() { C.free(p) }
}

// MakeBoolArray answers the C array of the elements, of C type bool, a MEOS
// function takes, and the function freeing it once the call returns, as
// #MakeTexts answers an array of texts. No element answers a nil array.
func MakeBoolArray(elems []bool) (unsafe.Pointer, func()) {
	if len(elems) == 0 {
		return nil, func() {}
	}
	p := C.malloc(C.size_t(len(elems)) * C.size_t(C.sizeof_bool))
	out := unsafe.Slice((*C.bool)(p), len(elems))
	for i, e := range elems {
		out[i] = C.bool(e)
	}
	return p, func() { C.free(p) }
}

// MakeSTBoxArray answers the C array of the elements, of C type STBox, a MEOS
// function takes, and the function freeing it once the call returns, as
// #MakeTexts answers an array of texts. No element answers a nil array.
func MakeSTBoxArray(elems []unsafe.Pointer) (unsafe.Pointer, func()) {
	if len(elems) == 0 {
		return nil, func() {}
	}
	p := C.malloc(C.size_t(len(elems)) * C.size_t(C.sizeof_STBox))
	out := unsafe.Slice((*C.STBox)(p), len(elems))
	for i, e := range elems {
		out[i] = *(*C.STBox)(e)
	}
	return p, func() { C.free(p) }
}

// MakeTBoxArray answers the C array of the elements, of C type TBox, a MEOS
// function takes, and the function freeing it once the call returns, as
// #MakeTexts answers an array of texts. No element answers a nil array.
func MakeTBoxArray(elems []unsafe.Pointer) (unsafe.Pointer, func()) {
	if len(elems) == 0 {
		return nil, func() {}
	}
	p := C.malloc(C.size_t(len(elems)) * C.size_t(C.sizeof_TBox))
	out := unsafe.Slice((*C.TBox)(p), len(elems))
	for i, e := range elems {
		out[i] = *(*C.TBox)(e)
	}
	return p, func() { C.free(p) }
}

// MakeTPCBoxArray answers the C array of the elements, of C type TPCBox, a MEOS
// function takes, and the function freeing it once the call returns, as
// #MakeTexts answers an array of texts. No element answers a nil array.
func MakeTPCBoxArray(elems []unsafe.Pointer) (unsafe.Pointer, func()) {
	if len(elems) == 0 {
		return nil, func() {}
	}
	p := C.malloc(C.size_t(len(elems)) * C.size_t(C.sizeof_TPCBox))
	out := unsafe.Slice((*C.TPCBox)(p), len(elems))
	for i, e := range elems {
		out[i] = *(*C.TPCBox)(e)
	}
	return p, func() { C.free(p) }
}

// MakeTimestampTzArray answers the C array of the elements, of C type TimestampTz, a MEOS
// function takes, and the function freeing it once the call returns, as
// #MakeTexts answers an array of texts. No element answers a nil array.
func MakeTimestampTzArray(elems []int64) (unsafe.Pointer, func()) {
	if len(elems) == 0 {
		return nil, func() {}
	}
	p := C.malloc(C.size_t(len(elems)) * C.size_t(C.sizeof_TimestampTz))
	out := unsafe.Slice((*C.TimestampTz)(p), len(elems))
	for i, e := range elems {
		out[i] = C.TimestampTz(e)
	}
	return p, func() { C.free(p) }
}
