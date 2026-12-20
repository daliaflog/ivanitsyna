package hw10programoptimization

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"
)

func BenchmarkGetDomainStat(b *testing.B) {
	r, err := zip.OpenReader("testdata/users.dat.zip")
	if err != nil {
		b.Fatal(err)
	}

	defer r.Close()

	f, err := r.File[0].Open()
	if err != nil {
		b.Fatal(err)
	}

	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if _, err := GetDomainStat(bytes.NewReader(data), "biz"); err != nil {
			b.Fatal(err)
		}
	}
}

func TestDomainBoundaries(t *testing.T) {
	data := `{"Email":"name.com@Ex.Com"} {} {"Email":"x@EX.COM.au"} {"Email":"x@ex.COM"}`
	stat, err := GetDomainStat(bytes.NewBufferString(data), "com")
	if err != nil || len(stat) != 1 || stat["ex.com"] != 2 {
		t.Fatal(stat, err)
	}

	if _, err = GetDomainStat(bytes.NewBufferString("{"), "com"); err == nil {
		t.Fatal("invalid json")
	}

	stat, err = GetDomainStat(bytes.NewReader(nil), "com")
	if err != nil || len(stat) != 0 {
		t.Fatal(stat, err)
	}
}

func TestCompoundDomain(t *testing.T) {
	data := `{"Email":"x@EX.Com.AU"} {"Email":"x@com.au"} {"Email":"x@badcom.au"} {"Email":"x@com.au.org"}`
	stat, err := GetDomainStat(bytes.NewBufferString(data), "CoM.Au")

	if err != nil || len(stat) != 2 || stat["ex.com.au"] != 1 || stat["com.au"] != 1 {
		t.Fatal(stat, err)
	}
}
