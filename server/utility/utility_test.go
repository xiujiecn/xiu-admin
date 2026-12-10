// package utility
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package utility

import "testing"

func TestIsTrustedProxy(t *testing.T) {
	cases := []struct {
		name    string
		remote  string
		trusted []string
		want    bool
	}{
		{name: "empty list", remote: "127.0.0.1", trusted: nil, want: false},
		{name: "exact ip", remote: "127.0.0.1", trusted: []string{"127.0.0.1"}, want: true},
		{name: "cidr", remote: "10.1.2.3", trusted: []string{"10.0.0.0/8"}, want: true},
		{name: "cidr miss", remote: "192.168.1.1", trusted: []string{"10.0.0.0/8"}, want: false},
		{name: "invalid remote", remote: "not-an-ip", trusted: []string{"127.0.0.1"}, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isTrustedProxy(tc.remote, tc.trusted); got != tc.want {
				t.Fatalf("isTrustedProxy(%q, %v) = %v, want %v", tc.remote, tc.trusted, got, tc.want)
			}
		})
	}
}
