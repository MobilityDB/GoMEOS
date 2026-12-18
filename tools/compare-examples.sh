#!/usr/bin/env bash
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

# Each program under examples/ ports a C program of MobilityDB's meos/examples. This builds each
# C program against the installed libmeos, runs it and its Go port in UTC from one copy of
# meos/examples (the directory whose data/ both read and write), and fails when the two print
# anything different, the C program's elapsed-time line aside, which no port prints.
#
# Usage: tools/compare-examples.sh <MobilityDB checkout>
# The installed libmeos is found through pkg-config (PKG_CONFIG_PATH), as the Go build finds it.
set -euo pipefail

mdb=${1:?usage: tools/compare-examples.sh <MobilityDB checkout>}
repo=$(cd "$(dirname "$0")/.." && pwd)

# The C program of meos/examples and the directory under examples/ that ports it
pairs=(
  "01_hello_world.c helloworld"
  "03_ais_assemble.c ais/assemble"
  "05_berlinmod_disassemble.c BerlinMOD/disassembling"
  "06_berlinmod_clip.c BerlinMOD/clipping"
  "08_berlinmod_simplify.c BerlinMOD/simplifying"
  "ais_transform.c transform"
  "floatspanset_agg.c floatspanset_agg"
  "geo_inout.c geoinout"
)

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cp -r "$mdb/meos/examples" "$work/examples"
mkdir -p "$work/bin" "$work/out"

# The elapsed time a C program prints is the one line no two runs share
elapsed='^The program took .* seconds to execute$'

failed=0
for pair in "${pairs[@]}"; do
  read -r cprog goport <<<"$pair"
  name=${cprog%.c}
  cc -o "$work/bin/$name" "$mdb/meos/examples/$cprog" $(pkg-config --cflags --libs meos) -lm
  (cd "$repo" && go build -o "$work/bin/go_$name" "./examples/$goport")
  # A program that fails stops the script here (set -e); the filter runs on what it printed
  (cd "$work/examples" && TZ=UTC "$work/bin/$name" > "$work/out/$name.c.raw")
  (cd "$work/examples" && TZ=UTC "$work/bin/go_$name" > "$work/out/$name.go.raw")
  grep -v "$elapsed" "$work/out/$name.c.raw" > "$work/out/$name.c.txt" || [ $? -eq 1 ]
  grep -v "$elapsed" "$work/out/$name.go.raw" > "$work/out/$name.go.txt" || [ $? -eq 1 ]
  if diff "$work/out/$name.c.txt" "$work/out/$name.go.txt" > "$work/out/$name.diff"; then
    echo "same output: examples/$goport and meos/examples/$cprog ($(wc -l < "$work/out/$name.c.txt") lines)"
  else
    echo "::error::examples/$goport prints what meos/examples/$cprog does not:"
    head -40 "$work/out/$name.diff"
    failed=1
  fi
done
exit $failed
