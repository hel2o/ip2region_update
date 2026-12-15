package main

import (
	"strings"

	"github.com/hel2o/ip2region/internal/geo"
	"github.com/hel2o/ip2region/internal/regions"
)

// cleanGeo 去掉 GeoInfo 六段里的水印和重复层级，返回是否有改动。
//
// parse 阶段已经清洗过水印，这里再兜一层：
// enrich / legacy / 自定义覆盖都可能从旧数据里把水印又带进来。
//
// 重复层级的处理规则是「同名时清掉市」：
//   - 直辖市/特别行政区：省=北京市、市=北京市 → 市是冗余（行政区划上就不存在地级市）
//   - 市与区县同名（洛杉矶市 / 洛杉矶县、东莞不设区）：保留更精确的区县
//
// 省和区县都不动，因为它们一个是最粗粒度、一个是最细粒度，清掉丢的信息更多。
func cleanGeo(g *geo.GeoInfo) bool {
	before := *g
	g.Country = regions.StripWatermark(g.Country)
	g.Province = regions.StripWatermark(g.Province)
	g.City = regions.StripWatermark(g.City)
	g.County = regions.StripWatermark(g.County)
	g.Town = regions.StripWatermark(g.Town)
	g.ISP = regions.StripWatermark(g.ISP)

	if g.City != "" && (g.City == g.Province || g.City == g.County) {
		g.City = ""
	}
	// 区县与省同名（"德国|汉堡|汉堡|汉堡" 这种三层全同名）时，省优先
	if g.County != "" && g.County == g.Province {
		g.County = ""
	}
	return *g != before
}

// washNoisyGeoCN 清掉 GeoCN 在同一 /24 内给出的碎片化区县，返回被改动的段数。
//
// GeoCN 的区县编码是按小片段填的：一个 /24 里常被切成几十个 2~6 IP 的小段，
// 每个小段给一个不同的区县（典型：106.61.159.0/24 出现盘龙/寻甸/五华/西山/东川…15 个区县，
// 百度只说"昆明市"）。256 个 IP 不可能横跨 5 个以上区县，判定为噪声：
// 清空区县和镇，保留市。
//
// 例外：中国移动的号段池，城市/区县本来就随 SIM 归属变化（一个 /24 里三个市都正常），
// 这是真数据，不能洗。
func washNoisyGeoCN(segs []geo.Segment) int {
	type blockStat struct {
		segs     int
		counties map[string]struct{}
	}
	blocks := make(map[uint32]*blockStat, 8192)
	for i := range segs {
		if segs[i].Geo.Country != "中国" {
			continue
		}
		b := segs[i].Start >> 8
		st := blocks[b]
		if st == nil {
			st = &blockStat{counties: make(map[string]struct{})}
			blocks[b] = st
		}
		st.segs++
		if c := segs[i].Geo.County; c != "" {
			st.counties[c] = struct{}{}
		}
	}
	n := 0
	for i := range segs {
		g := &segs[i].Geo
		if g.Country != "中国" {
			continue
		}
		if g.County == "" {
			continue
		}
		st := blocks[segs[i].Start>>8]
		if st.segs < 10 || len(st.counties) < 5 {
			continue
		}
		if strings.Contains(g.ISP, "移动") {
			continue
		}
		g.County, g.Town = "", ""
		n++
	}
	return n
}

// sanitizeSegments 就地清洗全部段，返回被改动的段数。
func sanitizeSegments(segs []geo.Segment) int {
	n := 0
	for i := range segs {
		if cleanGeo(&segs[i].Geo) {
			n++
		}
	}
	return n
}

// countDuplicateLevels 统计还存在重复层级的段数（verify 用来防回归）。
// 判断条件必须和 cleanGeo 的清空规则一致，否则会误报/漏报。
func countDuplicateLevels(segs []geo.Segment) int {
	n := 0
	for _, s := range segs {
		g := s.Geo
		if (g.City != "" && (g.City == g.Province || g.City == g.County)) ||
			(g.County != "" && g.County == g.Province) {
			n++
		}
	}
	return n
}

// countWatermarks 统计还带 CZ88 水印的段数（verify 用来防回归）。
func countWatermarks(segs []geo.Segment) int {
	n := 0
	for _, s := range segs {
		if regions.HasWatermark(s.Geo.String()) {
			n++
		}
	}
	return n
}
