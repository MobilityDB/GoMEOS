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

// MeosProjGetContext wraps MEOS C function meos_proj_get_context.
func MeosProjGetContext() (_r0 *PJContext, _err error) {
	C.meos_errno_reset()
	_cret := C.meos_proj_get_context()
	if _err = meosError(); _err != nil {
		return
	}
	return &PJContext{_inner: _cret}, nil
}

// DatumGeoRound wraps MEOS C function datum_geo_round.
func DatumGeoRound(value uintptr, size uintptr) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.datum_geo_round(C.Datum(value), C.Datum(size))
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// PointRound wraps MEOS C function point_round.
func PointRound(gs *Geom, maxdd int) (_r0 *Geom, _err error) {
	var _n_maxdd int32
	if _n_maxdd, _err = Int32Of(maxdd, "PointRound(maxdd)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.point_round(gs._inner, C.int(_n_maxdd))
	if _err = meosError(); _err != nil {
		return
	}
	return &Geom{_inner: _cret}, nil
}

// GeogCentroid wraps MEOS C function geog_centroid.
func GeogCentroid(gs *Geom, use_spheroid bool) (_r0 *Geom, _err error) {
	C.meos_errno_reset()
	_cret := C.geog_centroid(gs._inner, C.bool(use_spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return &Geom{_inner: _cret}, nil
}

// GeogShortestline wraps MEOS C function geog_shortestline.
func GeogShortestline(gs1 *Geom, gs2 *Geom, use_spheroid bool) (_r0 *Geom, _err error) {
	C.meos_errno_reset()
	_cret := C.geog_shortestline(gs1._inner, gs2._inner, C.bool(use_spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return &Geom{_inner: _cret}, nil
}

// GeomCentroid wraps MEOS C function geom_centroid.
func GeomCentroid(gs *Geom) (_r0 *Geom, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_centroid(gs._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Geom{_inner: _cret}, nil
}

// GeomShortestline wraps MEOS C function geom_shortestline.
func GeomShortestline(gs1 *Geom, gs2 *Geom) (_r0 *Geom, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_shortestline(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Geom{_inner: _cret}, nil
}

// GeomShortestline2d wraps MEOS C function geom_shortestline2d.
func GeomShortestline2d(gs1 *Geom, gs2 *Geom) (_r0 *Geom, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_shortestline2d(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Geom{_inner: _cret}, nil
}

// GeomShortestline3d wraps MEOS C function geom_shortestline3d.
func GeomShortestline3d(gs1 *Geom, gs2 *Geom) (_r0 *Geom, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_shortestline3d(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Geom{_inner: _cret}, nil
}

// GeogContains wraps MEOS C function geog_contains.
func GeogContains(gs1 *Geom, gs2 *Geom) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geog_contains(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeogCovers wraps MEOS C function geog_covers.
func GeogCovers(gs1 *Geom, gs2 *Geom) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geog_covers(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeogDisjoint wraps MEOS C function geog_disjoint.
func GeogDisjoint(gs1 *Geom, gs2 *Geom, use_spheroid bool) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geog_disjoint(gs1._inner, gs2._inner, C.bool(use_spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeogDwithin wraps MEOS C function geog_dwithin.
func GeogDwithin(g1 *Geom, g2 *Geom, tolerance float64, use_spheroid bool) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geog_dwithin(g1._inner, g2._inner, C.double(tolerance), C.bool(use_spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeogIntersects wraps MEOS C function geog_intersects.
func GeogIntersects(gs1 *Geom, gs2 *Geom, use_spheroid bool) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geog_intersects(gs1._inner, gs2._inner, C.bool(use_spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeogTouches wraps MEOS C function geog_touches.
func GeogTouches(gs1 *Geom, gs2 *Geom) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geog_touches(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeomContains wraps MEOS C function geom_contains.
func GeomContains(gs1 *Geom, gs2 *Geom) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_contains(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeomCovers wraps MEOS C function geom_covers.
func GeomCovers(gs1 *Geom, gs2 *Geom) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_covers(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeomDisjoint wraps MEOS C function geom_disjoint.
func GeomDisjoint(gs1 *Geom, gs2 *Geom) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_disjoint(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeomDisjoint2d wraps MEOS C function geom_disjoint2d.
func GeomDisjoint2d(gs1 *Geom, gs2 *Geom) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_disjoint2d(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeomDwithin wraps MEOS C function geom_dwithin.
func GeomDwithin(gs1 *Geom, gs2 *Geom, dist float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_dwithin(gs1._inner, gs2._inner, C.double(dist))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeomDwithin2d wraps MEOS C function geom_dwithin2d.
func GeomDwithin2d(gs1 *Geom, gs2 *Geom, dist float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_dwithin2d(gs1._inner, gs2._inner, C.double(dist))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeomDwithin3d wraps MEOS C function geom_dwithin3d.
func GeomDwithin3d(gs1 *Geom, gs2 *Geom, dist float64) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_dwithin3d(gs1._inner, gs2._inner, C.double(dist))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeomIntersects wraps MEOS C function geom_intersects.
func GeomIntersects(gs1 *Geom, gs2 *Geom) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_intersects(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeomIntersects2d wraps MEOS C function geom_intersects2d.
func GeomIntersects2d(gs1 *Geom, gs2 *Geom) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_intersects2d(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeomIntersects3d wraps MEOS C function geom_intersects3d.
func GeomIntersects3d(gs1 *Geom, gs2 *Geom) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_intersects3d(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeomRelate wraps MEOS C function geom_relate.
func GeomRelate(gs1 *Geom, gs2 *Geom) (_r0 string, _err error) {
	var _size C.size_t
	C.meos_errno_reset()
	_cret := C.geom_relate(gs1._inner, gs2._inner, &_size)
	if _err = meosError(); _err != nil {
		return
	}
	defer C.meos_free(unsafe.Pointer(_cret))
	return takeString(_cret, _size), nil
}

// GeomRelatePattern wraps MEOS C function geom_relate_pattern.
func GeomRelatePattern(gs1 *Geom, gs2 *Geom, patt string) (_r0 bool, _err error) {
	_c_patt := C.CString(patt)
	defer C.free(unsafe.Pointer(_c_patt))
	C.meos_errno_reset()
	_cret := C.geom_relate_pattern(gs1._inner, gs2._inner, _c_patt)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeomTouches wraps MEOS C function geom_touches.
func GeomTouches(gs1 *Geom, gs2 *Geom) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_touches(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeogArea wraps MEOS C function geog_area.
func GeogArea(gs *Geom, use_spheroid bool) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.geog_area(gs._inner, C.bool(use_spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// GeogDistance wraps MEOS C function geog_distance.
func GeogDistance(g1 *Geom, g2 *Geom, use_spheroid bool) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.geog_distance(g1._inner, g2._inner, C.bool(use_spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// GeogLength wraps MEOS C function geog_length.
func GeogLength(gs *Geom, use_spheroid bool) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.geog_length(gs._inner, C.bool(use_spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// GeogPerimeter wraps MEOS C function geog_perimeter.
func GeogPerimeter(gs *Geom, use_spheroid bool) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.geog_perimeter(gs._inner, C.bool(use_spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// GeomArea wraps MEOS C function geom_area.
func GeomArea(gs *Geom) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_area(gs._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// GeomDistance wraps MEOS C function geom_distance.
func GeomDistance(gs1 *Geom, gs2 *Geom) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_distance(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// GeomDistance2d wraps MEOS C function geom_distance2d.
func GeomDistance2d(gs1 *Geom, gs2 *Geom) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_distance2d(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// GeomDistance3d wraps MEOS C function geom_distance3d.
func GeomDistance3d(gs1 *Geom, gs2 *Geom) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_distance3d(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// GeomLength wraps MEOS C function geom_length.
func GeomLength(gs *Geom) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_length(gs._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// GeomMaxDistance wraps MEOS C function geom_max_distance.
func GeomMaxDistance(gs1 *Geom, gs2 *Geom) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_max_distance(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// GeomMaxDistance2d wraps MEOS C function geom_max_distance2d.
func GeomMaxDistance2d(gs1 *Geom, gs2 *Geom) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_max_distance2d(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// GeomMaxDistance3d wraps MEOS C function geom_max_distance3d.
func GeomMaxDistance3d(gs1 *Geom, gs2 *Geom) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_max_distance3d(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// GeomPerimeter wraps MEOS C function geom_perimeter.
func GeomPerimeter(gs *Geom) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_perimeter(gs._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// GeoScaleGeoIntl wraps MEOS C function geo_scale_geo_intl.
func GeoScaleGeoIntl(gs *Geom, scale *Geom, sorigin *Geom) (_r0 *Geom, _err error) {
	C.meos_errno_reset()
	_cret := C.geo_scale_geo_intl(gs._inner, scale._inner, sorigin._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Geom{_inner: _cret}, nil
}

// STBOXSet wraps MEOS C function stbox_set.
func STBOXSet(hasx bool, hasz bool, geodetic bool, srid int32, xmin float64, xmax float64, ymin float64, ymax float64, zmin float64, zmax float64, s *Span) (_r0 *STBox, _err error) {
	var _out_result C.STBox
	C.meos_errno_reset()
	C.stbox_set(C.bool(hasx), C.bool(hasz), C.bool(geodetic), C.int32_t(srid), C.double(xmin), C.double(xmax), C.double(ymin), C.double(ymax), C.double(zmin), C.double(zmax), s._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: &_out_result}, nil
}

// GboxSetSTBOX wraps MEOS C function gbox_set_stbox.
func GboxSetSTBOX(bbox *GBox, srid int32) (_r0 *STBox, _err error) {
	var _out_result C.STBox
	C.meos_errno_reset()
	C.gbox_set_stbox(bbox._inner, C.int32_t(srid), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: &_out_result}, nil
}

// GeoSetSTBOX wraps MEOS C function geo_set_stbox.
func GeoSetSTBOX(gs *Geom) (_r0 bool, _r1 *STBox, _err error) {
	var _out_result C.STBox
	C.meos_errno_reset()
	_cret := C.geo_set_stbox(gs._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), &STBox{_inner: &_out_result}, nil
}

// GeoarrSetSTBOX wraps MEOS C function geoarr_set_stbox.
func GeoarrSetSTBOX(values unsafe.Pointer, count int) (_r0 *STBox, _err error) {
	var _n_count int32
	if _n_count, _err = Int32Of(count, "GeoarrSetSTBOX(count)"); _err != nil {
		return
	}
	var _out_result C.STBox
	C.meos_errno_reset()
	C.geoarr_set_stbox((*C.Datum)(unsafe.Pointer(values)), C.int(_n_count), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: &_out_result}, nil
}

// SpatialSetSTBOX wraps MEOS C function spatial_set_stbox.
func SpatialSetSTBOX(d uintptr, basetype MeosType) (_r0 bool, _r1 *STBox, _err error) {
	var _out_result C.STBox
	C.meos_errno_reset()
	_cret := C.spatial_set_stbox(C.Datum(d), C.MeosType(basetype), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), &STBox{_inner: &_out_result}, nil
}

// SpatialsetSetSTBOX wraps MEOS C function spatialset_set_stbox.
func SpatialsetSetSTBOX(set *Set) (_r0 *STBox, _err error) {
	var _out_result C.STBox
	C.meos_errno_reset()
	C.spatialset_set_stbox(set._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: &_out_result}, nil
}

// DistanceSpatialsetValue wraps MEOS C function distance_spatialset_value.
func DistanceSpatialsetValue(s *Set, value uintptr, spheroid bool) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_spatialset_value(s._inner, C.Datum(value), C.bool(spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// DistanceSpatialsetSpatialset wraps MEOS C function distance_spatialset_spatialset.
func DistanceSpatialsetSpatialset(s1 *Set, s2 *Set, spheroid bool) (_r0 uintptr, _err error) {
	C.meos_errno_reset()
	_cret := C.distance_spatialset_spatialset(s1._inner, s2._inner, C.bool(spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return uintptr(_cret), nil
}

// STBOXSetBox3d wraps MEOS C function stbox_set_box3d.
func STBOXSetBox3d(bbox *STBox) (_r0 *Box3D, _err error) {
	var _out_result C.BOX3D
	C.meos_errno_reset()
	C.stbox_set_box3d(bbox._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return &Box3D{_inner: &_out_result}, nil
}

// STBOXSetGbox wraps MEOS C function stbox_set_gbox.
func STBOXSetGbox(bbox *STBox) (_r0 *GBox, _err error) {
	var _out_result C.GBOX
	C.meos_errno_reset()
	C.stbox_set_gbox(bbox._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return &GBox{_inner: &_out_result}, nil
}

// TstzsetSetSTBOX wraps MEOS C function tstzset_set_stbox.
func TstzsetSetSTBOX(s *Set) (_r0 *STBox, _err error) {
	var _out_result C.STBox
	C.meos_errno_reset()
	C.tstzset_set_stbox(s._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: &_out_result}, nil
}

// TimestamptzSetSTBOX wraps MEOS C function timestamptz_set_stbox.
func TimestamptzSetSTBOX(t int64) (_r0 *STBox, _err error) {
	var _out_result C.STBox
	C.meos_errno_reset()
	C.timestamptz_set_stbox(C.TimestampTz(t), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: &_out_result}, nil
}

// TstzspanSetSTBOX wraps MEOS C function tstzspan_set_stbox.
func TstzspanSetSTBOX(s *Span) (_r0 *STBox, _err error) {
	var _out_result C.STBox
	C.meos_errno_reset()
	C.tstzspan_set_stbox(s._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: &_out_result}, nil
}

// TstzspansetSetSTBOX wraps MEOS C function tstzspanset_set_stbox.
func TstzspansetSetSTBOX(s *SpanSet) (_r0 *STBox, _err error) {
	var _out_result C.STBox
	C.meos_errno_reset()
	C.tstzspanset_set_stbox(s._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: &_out_result}, nil
}

// STBOXExpand wraps MEOS C function stbox_expand.
func STBOXExpand(box1 *STBox, box2 *STBox) (_err error) {
	C.meos_errno_reset()
	C.stbox_expand(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// STBOXExpandSpaceSet wraps MEOS C function stbox_expand_space_set.
func STBOXExpandSpaceSet(bbox *STBox, d float64) (_r0 bool, _r1 *STBox, _err error) {
	var _out_result C.STBox
	C.meos_errno_reset()
	_cret := C.stbox_expand_space_set(bbox._inner, C.double(d), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), &STBox{_inner: &_out_result}, nil
}

// STBOXShiftScaleTimeIntl wraps MEOS C function stbox_shift_scale_time_intl.
func STBOXShiftScaleTimeIntl(bbox *STBox, shift *Interval, duration *Interval) (_r0 *STBox, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_shift_scale_time_intl(bbox._inner, shift._inner, duration._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: _cret}, nil
}

// STBOXContains wraps MEOS C function stbox_contains.
func STBOXContains(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_contains(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXContained wraps MEOS C function stbox_contained.
func STBOXContained(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_contained(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXOverlaps wraps MEOS C function stbox_overlaps.
func STBOXOverlaps(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_overlaps(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXSame wraps MEOS C function stbox_same.
func STBOXSame(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_same(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXAdjacent wraps MEOS C function stbox_adjacent.
func STBOXAdjacent(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_adjacent(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXContiguous wraps MEOS C function stbox_contiguous.
func STBOXContiguous(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_contiguous(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXLeft wraps MEOS C function stbox_left.
func STBOXLeft(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_left(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXRight wraps MEOS C function stbox_right.
func STBOXRight(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_right(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXOverleft wraps MEOS C function stbox_overleft.
func STBOXOverleft(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_overleft(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXOverright wraps MEOS C function stbox_overright.
func STBOXOverright(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_overright(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXBelow wraps MEOS C function stbox_below.
func STBOXBelow(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_below(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXAbove wraps MEOS C function stbox_above.
func STBOXAbove(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_above(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXOverbelow wraps MEOS C function stbox_overbelow.
func STBOXOverbelow(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_overbelow(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXOverabove wraps MEOS C function stbox_overabove.
func STBOXOverabove(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_overabove(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXFront wraps MEOS C function stbox_front.
func STBOXFront(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_front(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXBack wraps MEOS C function stbox_back.
func STBOXBack(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_back(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXOverfront wraps MEOS C function stbox_overfront.
func STBOXOverfront(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_overfront(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXOverback wraps MEOS C function stbox_overback.
func STBOXOverback(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_overback(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXBefore wraps MEOS C function stbox_before.
func STBOXBefore(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_before(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXAfter wraps MEOS C function stbox_after.
func STBOXAfter(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_after(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXOverbefore wraps MEOS C function stbox_overbefore.
func STBOXOverbefore(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_overbefore(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// STBOXOverafter wraps MEOS C function stbox_overafter.
func STBOXOverafter(box1 *STBox, box2 *STBox) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_overafter(box1._inner, box2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// InterSTBOXSTBOX wraps MEOS C function inter_stbox_stbox.
func InterSTBOXSTBOX(box1 *STBox, box2 *STBox) (_r0 bool, _r1 *STBox, _err error) {
	var _out_result C.STBox
	C.meos_errno_reset()
	_cret := C.inter_stbox_stbox(box1._inner, box2._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), &STBox{_inner: &_out_result}, nil
}

// STBOXGeo wraps MEOS C function stbox_geo.
func STBOXGeo(bbox *STBox) (_r0 *Geom, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_geo(bbox._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Geom{_inner: _cret}, nil
}

// STBOXSortkeyIntl wraps MEOS C function stbox_sortkey_intl.
func STBOXSortkeyIntl(bbox *STBox, size unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_sortkey_intl(bbox._inner, (*C.size_t)(unsafe.Pointer(size)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TgeogpointinstIn wraps MEOS C function tgeogpointinst_in.
func TgeogpointinstIn(str string) (_r0 *TInstant, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tgeogpointinst_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TgeogpointseqIn wraps MEOS C function tgeogpointseq_in.
func TgeogpointseqIn(str string, interp InterpType) (_r0 *TSequence, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tgeogpointseq_in(_c_str, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TgeogpointseqsetIn wraps MEOS C function tgeogpointseqset_in.
func TgeogpointseqsetIn(str string) (_r0 *TSequenceSet, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tgeogpointseqset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TgeompointinstIn wraps MEOS C function tgeompointinst_in.
func TgeompointinstIn(str string) (_r0 *TInstant, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tgeompointinst_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TgeompointseqIn wraps MEOS C function tgeompointseq_in.
func TgeompointseqIn(str string, interp InterpType) (_r0 *TSequence, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tgeompointseq_in(_c_str, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TgeompointseqsetIn wraps MEOS C function tgeompointseqset_in.
func TgeompointseqsetIn(str string) (_r0 *TSequenceSet, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tgeompointseqset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TgeographyinstIn wraps MEOS C function tgeographyinst_in.
func TgeographyinstIn(str string) (_r0 *TInstant, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tgeographyinst_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TgeographyseqIn wraps MEOS C function tgeographyseq_in.
func TgeographyseqIn(str string, interp InterpType) (_r0 *TSequence, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tgeographyseq_in(_c_str, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TgeographyseqsetIn wraps MEOS C function tgeographyseqset_in.
func TgeographyseqsetIn(str string) (_r0 *TSequenceSet, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tgeographyseqset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TgeometryinstIn wraps MEOS C function tgeometryinst_in.
func TgeometryinstIn(str string) (_r0 *TInstant, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tgeometryinst_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TgeometryseqIn wraps MEOS C function tgeometryseq_in.
func TgeometryseqIn(str string, interp InterpType) (_r0 *TSequence, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tgeometryseq_in(_c_str, C.interpType(interp))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TgeometryseqsetIn wraps MEOS C function tgeometryseqset_in.
func TgeometryseqsetIn(str string) (_r0 *TSequenceSet, _err error) {
	_c_str := C.CString(str)
	defer C.free(unsafe.Pointer(_c_str))
	C.meos_errno_reset()
	_cret := C.tgeometryseqset_in(_c_str)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TpointTfloatToGeomeasIntl wraps MEOS C function tpoint_tfloat_to_geomeas_intl.
func TpointTfloatToGeomeasIntl(tpoint *Temporal, meas *Temporal, segmentize bool) (_r0 bool, _r1 *Geom, _err error) {
	var _out_result *C.GSERIALIZED
	C.meos_errno_reset()
	_cret := C.tpoint_tfloat_to_geomeas_intl(tpoint._inner, meas._inner, C.bool(segmentize), &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), &Geom{_inner: _out_result}, nil
}

// TgeoScaleGeoIntl wraps MEOS C function tgeo_scale_geo_intl.
func TgeoScaleGeoIntl(temp *Temporal, scale *Geom, sorigin *Geom) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeo_scale_geo_intl(temp._inner, scale._inner, sorigin._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TspatialSetSTBOX wraps MEOS C function tspatial_set_stbox.
func TspatialSetSTBOX(temp *Temporal) (_r0 *STBox, _err error) {
	var _out_result C.STBox
	C.meos_errno_reset()
	C.tspatial_set_stbox(temp._inner, &_out_result)
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: &_out_result}, nil
}

// TgeoinstSetSTBOX wraps MEOS C function tgeoinst_set_stbox.
func TgeoinstSetSTBOX(inst *TInstant) (_r0 *STBox, _err error) {
	var _out_bbox C.STBox
	C.meos_errno_reset()
	C.tgeoinst_set_stbox(inst._inner, &_out_bbox)
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: &_out_bbox}, nil
}

// TspatialseqSetSTBOX wraps MEOS C function tspatialseq_set_stbox.
func TspatialseqSetSTBOX(seq *TSequence) (_r0 *STBox, _err error) {
	var _out_bbox C.STBox
	C.meos_errno_reset()
	C.tspatialseq_set_stbox(seq._inner, &_out_bbox)
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: &_out_bbox}, nil
}

// TspatialseqsetSetSTBOX wraps MEOS C function tspatialseqset_set_stbox.
func TspatialseqsetSetSTBOX(ss *TSequenceSet) (_r0 *STBox, _err error) {
	var _out_bbox C.STBox
	C.meos_errno_reset()
	C.tspatialseqset_set_stbox(ss._inner, &_out_bbox)
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: &_out_bbox}, nil
}

// TgeoRestrictElevation wraps MEOS C function tgeo_restrict_elevation.
func TgeoRestrictElevation(temp *Temporal, s *Span, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeo_restrict_elevation(temp._inner, s._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeoRestrictElevationIntl wraps MEOS C function tgeo_restrict_elevation_intl.
func TgeoRestrictElevationIntl(temp *Temporal, s *Span, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeo_restrict_elevation_intl(temp._inner, s._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeoRestrictGeom wraps MEOS C function tgeo_restrict_geom.
func TgeoRestrictGeom(temp *Temporal, gs *Geom, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeo_restrict_geom(temp._inner, gs._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeoRestrictSTBOX wraps MEOS C function tgeo_restrict_stbox.
func TgeoRestrictSTBOX(temp *Temporal, bbox *STBox, border_inc bool, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeo_restrict_stbox(temp._inner, bbox._inner, C.bool(border_inc), C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeoinstRestrictGeom wraps MEOS C function tgeoinst_restrict_geom.
func TgeoinstRestrictGeom(inst *TInstant, gs *Geom, atfunc bool) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeoinst_restrict_geom(inst._inner, gs._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TgeoinstRestrictSTBOX wraps MEOS C function tgeoinst_restrict_stbox.
func TgeoinstRestrictSTBOX(inst *TInstant, bbox *STBox, border_inc bool, atfunc bool) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeoinst_restrict_stbox(inst._inner, bbox._inner, C.bool(border_inc), C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TgeoseqRestrictGeom wraps MEOS C function tgeoseq_restrict_geom.
func TgeoseqRestrictGeom(seq *TSequence, gs *Geom, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeoseq_restrict_geom(seq._inner, gs._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeoseqRestrictSTBOX wraps MEOS C function tgeoseq_restrict_stbox.
func TgeoseqRestrictSTBOX(seq *TSequence, bbox *STBox, border_inc bool, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeoseq_restrict_stbox(seq._inner, bbox._inner, C.bool(border_inc), C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeoseqsetRestrictGeom wraps MEOS C function tgeoseqset_restrict_geom.
func TgeoseqsetRestrictGeom(ss *TSequenceSet, gs *Geom, atfunc bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeoseqset_restrict_geom(ss._inner, gs._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TgeoseqsetRestrictSTBOX wraps MEOS C function tgeoseqset_restrict_stbox.
func TgeoseqsetRestrictSTBOX(ss *TSequenceSet, bbox *STBox, border_inc bool, atfunc bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeoseqset_restrict_stbox(ss._inner, bbox._inner, C.bool(border_inc), C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// GeoEdgeCtxMake wraps MEOS C function geo_edge_ctx_make.
func GeoEdgeCtxMake(gs *Geom) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.geo_edge_ctx_make(gs._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// GeoIsPlanarLinear wraps MEOS C function geo_is_planar_linear.
func GeoIsPlanarLinear(gs *Geom) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geo_is_planar_linear(gs._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeoClipSubject wraps MEOS C function geo_clip_subject.
func GeoClipSubject(gs *Geom) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geo_clip_subject(gs._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeoIsPlanarAreal wraps MEOS C function geo_is_planar_areal.
func GeoIsPlanarAreal(gs *Geom) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geo_is_planar_areal(gs._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeoEveryPartBoundsArea wraps MEOS C function geo_every_part_bounds_area.
func GeoEveryPartBoundsArea(gs *Geom) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geo_every_part_bounds_area(gs._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeoIsPointSet wraps MEOS C function geo_is_point_set.
func GeoIsPointSet(gs *Geom) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geo_is_point_set(gs._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// GeoMeosCoverage wraps MEOS C function geo_meos_coverage.
func GeoMeosCoverage(gs *Geom) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.geo_meos_coverage(gs._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// GeoPointsCovered wraps MEOS C function geo_points_covered.
func GeoPointsCovered(pts *Geom, gs *Geom, covered bool) (_r0 *Geom, _err error) {
	C.meos_errno_reset()
	_cret := C.geo_points_covered(pts._inner, gs._inner, C.bool(covered))
	if _err = meosError(); _err != nil {
		return
	}
	return &Geom{_inner: _cret}, nil
}

// GeoClipLinearGeom wraps MEOS C function geo_clip_linear_geom.
func GeoClipLinearGeom(line *Geom, gs *Geom, inside bool) (_r0 *Geom, _err error) {
	C.meos_errno_reset()
	_cret := C.geo_clip_linear_geom(line._inner, gs._inner, C.bool(inside))
	if _err = meosError(); _err != nil {
		return
	}
	return &Geom{_inner: _cret}, nil
}

// GeoEdgeCtxFree wraps MEOS C function geo_edge_ctx_free.
func GeoEdgeCtxFree(ctx unsafe.Pointer) (_err error) {
	C.meos_errno_reset()
	C.geo_edge_ctx_free(unsafe.Pointer(ctx))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// GeoCovers2d wraps MEOS C function geo_covers2d.
func GeoCovers2d(gs1 *Geom, gs2 *Geom) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.geo_covers2d(gs1._inner, gs2._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TpointLinearInterGeom wraps MEOS C function tpoint_linear_inter_geom.
func TpointLinearInterGeom(temp *Temporal, gs *Geom, clip bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tpoint_linear_inter_geom(temp._inner, gs._inner, C.bool(clip))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TpointLinearInterGeomCtx wraps MEOS C function tpoint_linear_inter_geom_ctx.
func TpointLinearInterGeomCtx(temp *Temporal, ctx unsafe.Pointer, clip bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tpoint_linear_inter_geom_ctx(temp._inner, unsafe.Pointer(ctx), C.bool(clip))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TpointLinearDwithinGeom wraps MEOS C function tpoint_linear_dwithin_geom.
func TpointLinearDwithinGeom(temp *Temporal, gs *Geom, dist float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tpoint_linear_dwithin_geom(temp._inner, gs._inner, C.double(dist))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TpointLinearDwithinGeomCtx wraps MEOS C function tpoint_linear_dwithin_geom_ctx.
func TpointLinearDwithinGeomCtx(temp *Temporal, ctx unsafe.Pointer, dist float64) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tpoint_linear_dwithin_geom_ctx(temp._inner, unsafe.Pointer(ctx), C.double(dist))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TpointLinearDistanceGeom wraps MEOS C function tpoint_linear_distance_geom.
func TpointLinearDistanceGeom(temp *Temporal, gs *Geom) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tpoint_linear_distance_geom(temp._inner, gs._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TpointLinearRestrictGeom wraps MEOS C function tpoint_linear_restrict_geom.
func TpointLinearRestrictGeom(temp *Temporal, gs *Geom, atfunc bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tpoint_linear_restrict_geom(temp._inner, gs._inner, C.bool(atfunc))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// GeomMeosCoverage wraps MEOS C function geom_meos_coverage.
func GeomMeosCoverage(geom unsafe.Pointer) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.geom_meos_coverage((*C.LWGEOM)(unsafe.Pointer(geom)))
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// STBOXNad wraps MEOS C function stbox_nad.
func STBOXNad(box1 *STBox, box2 *STBox, spheroid bool) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.stbox_nad(box1._inner, box2._inner, C.bool(spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// SpatialSRID wraps MEOS C function spatial_srid.
func SpatialSRID(d uintptr, basetype MeosType) (_r0 int32, _err error) {
	C.meos_errno_reset()
	_cret := C.spatial_srid(C.Datum(d), C.MeosType(basetype))
	if _err = meosError(); _err != nil {
		return
	}
	return int32(_cret), nil
}

// SpatialSetSRID wraps MEOS C function spatial_set_srid.
func SpatialSetSRID(d uintptr, basetype MeosType, srid int32) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.spatial_set_srid(C.Datum(d), C.MeosType(basetype), C.int32_t(srid))
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TspatialinstSRID wraps MEOS C function tspatialinst_srid.
func TspatialinstSRID(inst *TInstant) (_r0 int, _err error) {
	C.meos_errno_reset()
	_cret := C.tspatialinst_srid(inst._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return int(_cret), nil
}

// TpointseqAzimuth wraps MEOS C function tpointseq_azimuth.
func TpointseqAzimuth(seq *TSequence) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tpointseq_azimuth(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TpointseqCumulativeLength wraps MEOS C function tpointseq_cumulative_length.
func TpointseqCumulativeLength(seq *TSequence, prevlength float64, spheroid bool) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tpointseq_cumulative_length(seq._inner, C.double(prevlength), C.bool(spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TpointseqIsSimple wraps MEOS C function tpointseq_is_simple.
func TpointseqIsSimple(seq *TSequence) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tpointseq_is_simple(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TpointseqLength wraps MEOS C function tpointseq_length.
func TpointseqLength(seq *TSequence, spheroid bool) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.tpointseq_length(seq._inner, C.bool(spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TpointseqLinearTrajectory wraps MEOS C function tpointseq_linear_trajectory.
func TpointseqLinearTrajectory(seq *TSequence, unary_union bool) (_r0 *Geom, _err error) {
	C.meos_errno_reset()
	_cret := C.tpointseq_linear_trajectory(seq._inner, C.bool(unary_union))
	if _err = meosError(); _err != nil {
		return
	}
	return &Geom{_inner: _cret}, nil
}

// TgeoinstStboxes wraps MEOS C function tgeoinst_stboxes.
func TgeoinstStboxes(inst *TInstant) (_r0 *STBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeoinst_stboxes(inst._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: _cret}, nil
}

// TgeoseqStboxes wraps MEOS C function tgeoseq_stboxes.
func TgeoseqStboxes(seq *TSequence, count unsafe.Pointer) (_r0 *STBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeoseq_stboxes(seq._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: _cret}, nil
}

// TgeoseqSplitNStboxes wraps MEOS C function tgeoseq_split_n_stboxes.
func TgeoseqSplitNStboxes(seq *TSequence, max_count int, count unsafe.Pointer) (_r0 *STBox, _err error) {
	var _n_max_count int32
	if _n_max_count, _err = Int32Of(max_count, "TgeoseqSplitNStboxes(max_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tgeoseq_split_n_stboxes(seq._inner, C.int(_n_max_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: _cret}, nil
}

// TgeoseqSplitEachNStboxes wraps MEOS C function tgeoseq_split_each_n_stboxes.
func TgeoseqSplitEachNStboxes(seq *TSequence, elem_count int, count unsafe.Pointer) (_r0 *STBox, _err error) {
	var _n_elem_count int32
	if _n_elem_count, _err = Int32Of(elem_count, "TgeoseqSplitEachNStboxes(elem_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tgeoseq_split_each_n_stboxes(seq._inner, C.int(_n_elem_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: _cret}, nil
}

// TpointseqsetAzimuth wraps MEOS C function tpointseqset_azimuth.
func TpointseqsetAzimuth(ss *TSequenceSet) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tpointseqset_azimuth(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TpointseqsetCumulativeLength wraps MEOS C function tpointseqset_cumulative_length.
func TpointseqsetCumulativeLength(ss *TSequenceSet, spheroid bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tpointseqset_cumulative_length(ss._inner, C.bool(spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TpointseqsetIsSimple wraps MEOS C function tpointseqset_is_simple.
func TpointseqsetIsSimple(ss *TSequenceSet) (_r0 bool, _err error) {
	C.meos_errno_reset()
	_cret := C.tpointseqset_is_simple(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return bool(_cret), nil
}

// TpointseqsetLength wraps MEOS C function tpointseqset_length.
func TpointseqsetLength(ss *TSequenceSet, spheroid bool) (_r0 float64, _err error) {
	C.meos_errno_reset()
	_cret := C.tpointseqset_length(ss._inner, C.bool(spheroid))
	if _err = meosError(); _err != nil {
		return
	}
	return float64(_cret), nil
}

// TgeoseqsetStboxes wraps MEOS C function tgeoseqset_stboxes.
func TgeoseqsetStboxes(ss *TSequenceSet, count unsafe.Pointer) (_r0 *STBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeoseqset_stboxes(ss._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: _cret}, nil
}

// TgeoseqsetSplitNStboxes wraps MEOS C function tgeoseqset_split_n_stboxes.
func TgeoseqsetSplitNStboxes(ss *TSequenceSet, max_count int, count unsafe.Pointer) (_r0 *STBox, _err error) {
	var _n_max_count int32
	if _n_max_count, _err = Int32Of(max_count, "TgeoseqsetSplitNStboxes(max_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tgeoseqset_split_n_stboxes(ss._inner, C.int(_n_max_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: _cret}, nil
}

// TgeoseqsetSplitEachNStboxes wraps MEOS C function tgeoseqset_split_each_n_stboxes.
func TgeoseqsetSplitEachNStboxes(ss *TSequenceSet, elem_count int, count unsafe.Pointer) (_r0 *STBox, _err error) {
	var _n_elem_count int32
	if _n_elem_count, _err = Int32Of(elem_count, "TgeoseqsetSplitEachNStboxes(elem_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tgeoseqset_split_each_n_stboxes(ss._inner, C.int(_n_elem_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: _cret}, nil
}

// TgeoStboxesIntl wraps MEOS C function tgeo_stboxes_intl.
func TgeoStboxesIntl(temp *Temporal, count unsafe.Pointer) (_r0 *STBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeo_stboxes_intl(temp._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: _cret}, nil
}

// TgeoSplitNStboxesIntl wraps MEOS C function tgeo_split_n_stboxes_intl.
func TgeoSplitNStboxesIntl(temp *Temporal, box_count int, count unsafe.Pointer) (_r0 *STBox, _err error) {
	var _n_box_count int32
	if _n_box_count, _err = Int32Of(box_count, "TgeoSplitNStboxesIntl(box_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tgeo_split_n_stboxes_intl(temp._inner, C.int(_n_box_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: _cret}, nil
}

// TgeoSplitEachNStboxesIntl wraps MEOS C function tgeo_split_each_n_stboxes_intl.
func TgeoSplitEachNStboxesIntl(temp *Temporal, elem_count int, count unsafe.Pointer) (_r0 *STBox, _err error) {
	var _n_elem_count int32
	if _n_elem_count, _err = Int32Of(elem_count, "TgeoSplitEachNStboxesIntl(elem_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tgeo_split_each_n_stboxes_intl(temp._inner, C.int(_n_elem_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: _cret}, nil
}

// TgeoMergeNStboxesIntl wraps MEOS C function tgeo_merge_n_stboxes_intl.
func TgeoMergeNStboxesIntl(temp *Temporal, box_count int, count unsafe.Pointer) (_r0 *STBox, _err error) {
	var _n_box_count int32
	if _n_box_count, _err = Int32Of(box_count, "TgeoMergeNStboxesIntl(box_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tgeo_merge_n_stboxes_intl(temp._inner, C.int(_n_box_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: _cret}, nil
}

// TgeoMergeEachNStboxesIntl wraps MEOS C function tgeo_merge_each_n_stboxes_intl.
func TgeoMergeEachNStboxesIntl(temp *Temporal, elem_count int, count unsafe.Pointer) (_r0 *STBox, _err error) {
	var _n_elem_count int32
	if _n_elem_count, _err = Int32Of(elem_count, "TgeoMergeEachNStboxesIntl(elem_count)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tgeo_merge_each_n_stboxes_intl(temp._inner, C.int(_n_elem_count), (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: _cret}, nil
}

// TgeoMergeQueryStboxesIntl wraps MEOS C function tgeo_merge_query_stboxes_intl.
func TgeoMergeQueryStboxesIntl(temp *Temporal, query *STBox, count unsafe.Pointer) (_r0 *STBox, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeo_merge_query_stboxes_intl(temp._inner, query._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return &STBox{_inner: _cret}, nil
}

// TpointGetCoord wraps MEOS C function tpoint_get_coord.
func TpointGetCoord(temp *Temporal, coord int) (_r0 *Temporal, _err error) {
	var _n_coord int32
	if _n_coord, _err = Int32Of(coord, "TpointGetCoord(coord)"); _err != nil {
		return
	}
	C.meos_errno_reset()
	_cret := C.tpoint_get_coord(temp._inner, C.int(_n_coord))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeominstTgeoginst wraps MEOS C function tgeominst_tgeoginst.
func TgeominstTgeoginst(inst *TInstant, oper bool) (_r0 *TInstant, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeominst_tgeoginst(inst._inner, C.bool(oper))
	if _err = meosError(); _err != nil {
		return
	}
	return &TInstant{_inner: _cret}, nil
}

// TgeomseqTgeogseq wraps MEOS C function tgeomseq_tgeogseq.
func TgeomseqTgeogseq(seq *TSequence, oper bool) (_r0 *TSequence, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeomseq_tgeogseq(seq._inner, C.bool(oper))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequence{_inner: _cret}, nil
}

// TgeomseqsetTgeogseqset wraps MEOS C function tgeomseqset_tgeogseqset.
func TgeomseqsetTgeogseqset(ss *TSequenceSet, oper bool) (_r0 *TSequenceSet, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeomseqset_tgeogseqset(ss._inner, C.bool(oper))
	if _err = meosError(); _err != nil {
		return
	}
	return &TSequenceSet{_inner: _cret}, nil
}

// TgeomTgeog wraps MEOS C function tgeom_tgeog.
func TgeomTgeog(temp *Temporal, oper bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeom_tgeog(temp._inner, C.bool(oper))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TgeoTpoint wraps MEOS C function tgeo_tpoint.
func TgeoTpoint(temp *Temporal, oper bool) (_r0 *Temporal, _err error) {
	C.meos_errno_reset()
	_cret := C.tgeo_tpoint(temp._inner, C.bool(oper))
	if _err = meosError(); _err != nil {
		return
	}
	return &Temporal{_inner: _cret}, nil
}

// TspatialinstSetSRID wraps MEOS C function tspatialinst_set_srid.
func TspatialinstSetSRID(inst *TInstant, srid int32) (_err error) {
	C.meos_errno_reset()
	C.tspatialinst_set_srid(inst._inner, C.int32_t(srid))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// TpointseqMakeSimple wraps MEOS C function tpointseq_make_simple.
func TpointseqMakeSimple(seq *TSequence, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tpointseq_make_simple(seq._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TspatialseqSetSRID wraps MEOS C function tspatialseq_set_srid.
func TspatialseqSetSRID(seq *TSequence, srid int32) (_err error) {
	C.meos_errno_reset()
	C.tspatialseq_set_srid(seq._inner, C.int32_t(srid))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// TpointseqsetMakeSimple wraps MEOS C function tpointseqset_make_simple.
func TpointseqsetMakeSimple(ss *TSequenceSet, count unsafe.Pointer) (_r0 unsafe.Pointer, _err error) {
	C.meos_errno_reset()
	_cret := C.tpointseqset_make_simple(ss._inner, (*C.int)(unsafe.Pointer(count)))
	if _err = meosError(); _err != nil {
		return
	}
	return unsafe.Pointer(_cret), nil
}

// TspatialseqsetSetSRID wraps MEOS C function tspatialseqset_set_srid.
func TspatialseqsetSetSRID(ss *TSequenceSet, srid int32) (_err error) {
	C.meos_errno_reset()
	C.tspatialseqset_set_srid(ss._inner, C.int32_t(srid))
	if _err = meosError(); _err != nil {
		return
	}
	return nil
}

// TpointseqTwcentroid wraps MEOS C function tpointseq_twcentroid.
func TpointseqTwcentroid(seq *TSequence) (_r0 *Geom, _err error) {
	C.meos_errno_reset()
	_cret := C.tpointseq_twcentroid(seq._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Geom{_inner: _cret}, nil
}

// TpointseqsetTwcentroid wraps MEOS C function tpointseqset_twcentroid.
func TpointseqsetTwcentroid(ss *TSequenceSet) (_r0 *Geom, _err error) {
	C.meos_errno_reset()
	_cret := C.tpointseqset_twcentroid(ss._inner)
	if _err = meosError(); _err != nil {
		return
	}
	return &Geom{_inner: _cret}, nil
}
