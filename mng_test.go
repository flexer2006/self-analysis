package main

import "testing"

func TestConnStr(t *testing.T) {
	t.Parallel()

	invariants := [...]struct {
		name, host, port, db, src, want string
	}{
		{
			name: "basic_1",
			host: "127.0.0.1", port: "27017", db: "mondb", src: "mondb",
			want: `mongodb://127.0.0.1:27017/mondb?authSource=mondb&retryWrites=true`,
		},
		{
			name: "basic_2",
			host: "127.0.0.1", port: "27017", db: "my db", src: "admin",
			want: `mongodb://127.0.0.1:27017/my%20db?authSource=admin&retryWrites=true`,
		},
		{
			name: "basic_3",
			host: "db.example", port: "27018", db: "app", src: "$external",
			want: `mongodb://db.example:27018/app?authSource=%24external&retryWrites=true`,
		},
	}

	for _, tc := range invariants {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if conn := mngConnStr(tc.host, tc.port, tc.db, tc.src); conn != tc.want {
				t.Fatalf("got = %q, want %q", conn, tc.want)
			}
		})
	}
}
