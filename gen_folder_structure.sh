#!/usr/bin/env bash

mkdir -p tests/data_dir

for type in films series; do
    mkdir -p tests/data_dir/$type
    if [ "$type" == "films" ]; then
        for i in {1..10}; do
            mkdir -p "tests/data_dir/films/film_$i"
            touch "tests/data_dir/films/film_$i/film_$i.avi"
        done
        mkdir -p tests/data_dir/films/film_11
        mkdir -p tests/data_dir/films/film_11/BDMV/something
        touch tests/data_dir/films/film_11/BDMV/something/dat
    elif [ "$type" == "series" ]; then
        for i in {1..10}; do
            mkdir -p "tests/data_dir/series/series_$i"
            for j in {01..10}; do
                touch "tests/data_dir/series/series_$i/series_S01E$j.avi"
            done
        done
    fi
done
