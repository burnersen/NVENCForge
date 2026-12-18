//go:build windows && amd64

// NVENCForge (https://github.com/burnersen/NVENCForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package main

import "testing"

// Clean names keep the words of a title, also when they are on the drop
// list (up to 2.2.7 "Charlottes.Web" lost "Web", "Internal.Affairs" lost
// "Internal"); behind the title the release tags still go, and the kept
// markers stay at the end.
func TestCleanNamesKeepTheTitle(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		// Titles with words of the drop list.
		{"Charlottes.Web.2006.1080p.WEB-DL.x264", "Charlottes.Web.2006.1080p.x264"},
		{"Charlottes.Web.1080p.x264", "Charlottes.Web.1080p.x264"},
		{"Internal.Affairs.2019.1080p.BluRay.x264", "Internal.Affairs.2019.1080p.x264"},
		{"Avi.und.Ben.2020.1080p.h264", "Avi.und.Ben.2020.1080p.h264"},
		{"Serie.S01E01.Web.of.Lies.1080p.WEB.x264", "Serie.S01E01.Web.of.Lies.1080p.x264"},
		{"The.Proper.Way.2018.720p.WEB-DL.x265", "The.Proper.Way.2018.720p.x265"},
		{"DVD.Club.2021.1080p.h264", "DVD.Club.2021.1080p.h264"},
		{"TS.Eliot.Story.2019.1080p.x264", "TS.Eliot.Story.2019.1080p.x264"},
		// What went before still goes.
		{"Film.2019.1080p.WEB-DL.x264", "Film.2019.1080p.x264"},
		{"Film.2019.German.DL.1080p.BluRay.x264", "Film.2019.German.1080p.x264"},
		{"Film 2019 1080p WEB-DL x264", "Film.2019.1080p.x264"},
		{"Film.2019.1080p.h264.mp4", "Film.2019.1080p.h264"},
		{"Film.mkv.h264", "Film.h264"},
		{"Film.1080p.x264.WEB", "Film.1080p.x264"},
		{"video.h265.mp4.av1", "video.h265.av1"},
		{"Movie.2020.2160p.HDR.x265.10bit", "Movie.2020.2160p.hdr.x265.10bit"},
		{"Movie (2020) [1080p] {x264}", "Movie.2020.1080p.x264"},
		{"Mein Film #1 2020 1080p", "Mein.Film.Nr1.2020.1080p"},
		{"Some.Show.S02E05.Internal.720p.HDTV.x264", "Some.Show.S02E05.720p.x264"},
		{"Film.2019.Remux.1080p.x264", "Film.2019.1080p.x264"},
		{"Nur.Ein.Titel", "Nur.Ein.Titel"},
		{"1080p", "1080p"},
	} {
		got := cleanFileBaseName(c.in)
		if got != c.want {
			t.Errorf("cleanFileBaseName(%q) = %q, want %q", c.in, got, c.want)
		}
		if again := cleanFileBaseName(got); again != got {
			t.Errorf("not stable: %q -> %q -> %q", c.in, got, again)
		}
	}
}
