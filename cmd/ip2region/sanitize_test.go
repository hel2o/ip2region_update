package main

import (
	"testing"

	"github.com/hel2o/ip2region/internal/geo"
)

func TestCleanGeo(t *testing.T) {
	cases := []struct {
		name string
		in   geo.GeoInfo
		want geo.GeoInfo
	}{
		{
			name: "水印串",
			in:   geo.GeoInfo{Country: "泰国", ISP: "CZ88.NET"},
			want: geo.GeoInfo{Country: "泰国"},
		},
		{
			name: "水印与地名粘连",
			in:   geo.GeoInfo{Country: "中国", Town: "沙田区/CZ88.NET"},
			want: geo.GeoInfo{Country: "中国", Town: "沙田区"},
		},
		{
			name: "直辖市省=市",
			in:   geo.GeoInfo{Country: "中国", Province: "北京市", City: "北京市"},
			want: geo.GeoInfo{Country: "中国", Province: "北京市"},
		},
		{
			name: "特区省=市",
			in:   geo.GeoInfo{Country: "中国", Province: "香港特别行政区", City: "香港特别行政区", County: "新界"},
			want: geo.GeoInfo{Country: "中国", Province: "香港特别行政区", County: "新界"},
		},
		{
			name: "市县同名（洛杉矶）",
			in:   geo.GeoInfo{Country: "美国", Province: "加利福尼亚州", City: "洛杉矶", County: "洛杉矶"},
			want: geo.GeoInfo{Country: "美国", Province: "加利福尼亚州", County: "洛杉矶"},
		},
		{
			name: "三层全同名（汉堡）",
			in:   geo.GeoInfo{Country: "德国", Province: "汉堡", City: "汉堡", County: "汉堡"},
			want: geo.GeoInfo{Country: "德国", Province: "汉堡"},
		},
		{
			name: "正常数据不动",
			in:   geo.GeoInfo{Country: "中国", Province: "广东省", City: "广州市", County: "姑苏区", ISP: "中国电信"},
			want: geo.GeoInfo{Country: "中国", Province: "广东省", City: "广州市", County: "姑苏区", ISP: "中国电信"},
		},
		{
			name: "吉林省吉林市不算重复",
			in:   geo.GeoInfo{Country: "中国", Province: "吉林省", City: "吉林市"},
			want: geo.GeoInfo{Country: "中国", Province: "吉林省", City: "吉林市"},
		},
	}
	for _, c := range cases {
		g := c.in
		cleanGeo(&g)
		if g != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, g, c.want)
		}
	}
}

// TestWashNoisyGeoCN 覆盖 GeoCN 碎片化区县清洗：
// 一个 /24 里被切成 ≥10 段且出现 ≥5 个不同区县 → 判噪声，清掉区县；移动池子不动。
func TestWashNoisyGeoCN(t *testing.T) {
	base := uint32(0x6A3D9F00) // 106.61.159.0
	var segs []geo.Segment
	// 同一 /24 切成 12 个 2-IP 小段，12 个不同区县
	for i := 0; i < 12; i++ {
		s := base + uint32(i*2)
		segs = append(segs, geo.Segment{
			Start: s, End: s + 1,
			Geo: geo.GeoInfo{Country: "中国", Province: "云南省", City: "昆明市",
				County: []string{"盘龙区", "五华区", "西山区", "东川区", "嵩明县", "寻甸回族彝族自治县",
					"呈贡区", "晋宁区", "安宁市", "富民县", "宜良县", "石林彝族自治县"}[i], ISP: "中国电信"},
		})
	}
	// 另一个 /24：3 个区县，属正常，不动
	base2 := uint32(0x01020300)
	for i := 0; i < 3; i++ {
		s := base2 + uint32(i*8)
		segs = append(segs, geo.Segment{
			Start: s, End: s + 7,
			Geo: geo.GeoInfo{Country: "中国", Province: "广东省", City: "广州市",
				County: []string{"天河区", "越秀区", "海珠区"}[i], ISP: "中国电信"},
		})
	}
	// 移动池子：同样碎片化，但不清
	base3 := uint32(0xDF685000) // 223.104.80.0
	for i := 0; i < 12; i++ {
		s := base3 + uint32(i*2)
		segs = append(segs, geo.Segment{
			Start: s, End: s + 1,
			Geo: geo.GeoInfo{Country: "中国", Province: "广东省", City: "广州市",
				County: []string{"天河区", "越秀区", "海珠区", "白云区", "番禺区", "荔湾区",
					"黄埔区", "花都区", "南沙区", "从化区", "增城区", "天河区"}[i], ISP: "中国移动"},
		})
	}

	n := washNoisyGeoCN(segs)
	if n != 12 {
		t.Fatalf("应清洗 12 段，实际 %d", n)
	}
	for i := 0; i < 12; i++ {
		if segs[i].Geo.County != "" {
			t.Fatalf("电信段区县应被清空: %+v", segs[i].Geo)
		}
		if segs[i].Geo.City != "昆明市" {
			t.Fatalf("市应保留: %+v", segs[i].Geo)
		}
	}
	for i := 12; i < 15; i++ {
		if segs[i].Geo.County == "" {
			t.Fatalf("正常 /24 不该被洗: %+v", segs[i].Geo)
		}
	}
	for i := 15; i < 27; i++ {
		if segs[i].Geo.County == "" {
			t.Fatalf("移动池子不该被洗: %+v", segs[i].Geo)
		}
	}
}
