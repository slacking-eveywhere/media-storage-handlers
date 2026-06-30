#!/usr/bin/env bash
#
# Generate a realistic media tree used by the demo and the technical tests.
#
# The layout follows the conventions documented in SPECS.md:
#   movies/Title (Year)/Title (Year).ext            (+ optional .srt)
#   series/Title (Year)/SxxEyy Episode.ext          (+ optional .srt)
#   music/Artist/Album/NN - Track.ext               (+ cover.jpg)
#   ebooks/Author/Book.ext  and  ebooks/Collection/Author/Book.ext
#   documents/Document.ext
#
# By default files are tiny placeholders carrying the correct extension, which
# is all the scanner needs. Set USE_FFMPEG=1 to synthesise genuinely decodable
# media (1s silent audio / black video) when ffmpeg is available.
#
# Usage:
#   ./gen_folder_structure.sh [TARGET_DIR]
#
# TARGET_DIR defaults to tests/data_dir.

set -euo pipefail

TARGET="${1:-tests/data_dir}"
USE_FFMPEG="${USE_FFMPEG:-0}"

have_ffmpeg() { command -v ffmpeg >/dev/null 2>&1; }

# write_file PATH [KIND] — create a parent dir and emit a placeholder/real file.
# KIND is one of: video, audio, image, text (default text).
write_file() {
    local path="$1" kind="${2:-text}"
    mkdir -p "$(dirname "$path")"

    if [ "$USE_FFMPEG" = "1" ] && have_ffmpeg; then
        case "$kind" in
        video)
            ffmpeg -y -loglevel error -f lavfi -i color=c=black:s=320x240:d=1 \
                -f lavfi -i anullsrc -shortest "$path" </dev/null && return 0
            ;;
        audio)
            ffmpeg -y -loglevel error -f lavfi -i anullsrc=r=44100:cl=mono -t 1 "$path" </dev/null && return 0
            ;;
        image)
            ffmpeg -y -loglevel error -f lavfi -i color=c=gray:s=200x300:d=1 -frames:v 1 "$path" </dev/null && return 0
            ;;
        esac
    fi

    # Placeholder fallback: deterministic content with the right extension.
    printf 'placeholder %s\n' "$(basename "$path")" >"$path"
}

reset_target() {
    rm -rf "$TARGET"
    mkdir -p "$TARGET"
}

gen_movies() {
    local -a movies=(
        "The Matrix (1999):mkv"
        "Blade Runner (1982):mp4"
        "Spirited Away (2001):mkv"
        "Parasite (2019):mkv"
        "Mad Max Fury Road (2015):mp4"
    )
    for entry in "${movies[@]}"; do
        local title="${entry%%:*}" ext="${entry##*:}"
        local dir="$TARGET/movies/$title"
        write_file "$dir/$title.$ext" video
        write_file "$dir/$title.srt" text
    done

    # A disc-structure release represented by its BDMV folder.
    local bd="$TARGET/movies/Akira (1988)"
    write_file "$bd/BDMV/STREAM/00000.m2ts" video
}

gen_series() {
    gen_serie() {
        local title="$1" ext="$2"
        shift 2
        local dir="$TARGET/series/$title"
        for ep in "$@"; do
            write_file "$dir/$ep.$ext" video
            write_file "$dir/$ep.srt" text
        done
    }
    gen_serie "Breaking Bad (2008)" mkv \
        "S01E01 Pilot" "S01E02 Cat's in the Bag" "S01E03 And the Bag's in the River"
    gen_serie "Firefly (2002)" mkv \
        "S01E01 Serenity" "S01E02 The Train Job" "S01E03 Bushwhacked"
    gen_serie "The Office (2005)" mp4 \
        "S02E01 The Dundies" "S02E02 Sexual Harassment"
}

gen_music() {
    gen_album() {
        local artist="$1" album="$2" ext="$3"
        shift 3
        local dir="$TARGET/music/$artist/$album"
        write_file "$dir/cover.jpg" image
        local n=1
        for track in "$@"; do
            write_file "$dir/$(printf '%02d' "$n") - $track.$ext" audio
            n=$((n + 1))
        done
    }
    gen_album "Pink Floyd" "The Dark Side of the Moon" flac \
        "Speak to Me" "Breathe" "On the Run" "Time"
    gen_album "Daft Punk" "Discovery" mp3 \
        "One More Time" "Aerodynamic" "Digital Love"
}

gen_ebooks() {
    write_file "$TARGET/ebooks/George Orwell/1984.epub" text
    write_file "$TARGET/ebooks/George Orwell/Animal Farm.epub" text
    write_file "$TARGET/ebooks/Frank Herbert/Dune.mobi" text
    # A collection: Collection/Author/Book.ext.
    write_file "$TARGET/ebooks/The Sandman/Neil Gaiman/Preludes and Nocturnes.cbz" text
    write_file "$TARGET/ebooks/The Sandman/Neil Gaiman/The Doll's House.cbz" text
}

gen_documents() {
    write_file "$TARGET/documents/Invoice 2023.pdf" text
    write_file "$TARGET/documents/notes.txt" text
    write_file "$TARGET/documents/budget.csv" text
    write_file "$TARGET/documents/archive/backup.zip" text
}

main() {
    reset_target
    gen_movies
    gen_series
    gen_music
    gen_ebooks
    gen_documents

    echo "Generated media tree in '$TARGET':"
    if command -v tree >/dev/null 2>&1; then
        tree -L 2 "$TARGET"
    else
        find "$TARGET" -maxdepth 2 -mindepth 1 | sort
    fi
}

main
