# ip2region 项目长期记忆

## 发布流程（阿海，2026-12-15 明确要求，务必执行）
- **每次更新完（全量重建或自定义规则变更）必须一条龙做完，不要再等他说**：
  1. `git commit` + 推两个远程（GitHub 用普通 push；git.clifford.cn 要 `NO_PROXY=git.clifford.cn` 绕代理）
  2. 打 GitHub Release：`tag v<YYYYMMDD>`（同日第二次用 `.1` 后缀），资产名 `ip2region_<日期>.xdb`，上传到 hel2o/ip2region_update
  3. 更新 ip2region_update/README.md 里的版本号 / 探针时间 / 覆盖率并推送 main
  4. `./sync.sh` 同步 3 台机器 7 个目录并重载 4 个服务，最后 curl `https://network.clifford.cn/xdb/info` 确认 version/builtAt
- Release 说明只写**日期 + 覆盖范围 + 文件名/md5**，不要写变更明细（他要求过）。
- GitHub 没装 gh CLI：用 `git credential fill` 取 token 走 GitHub API，curl 必须带 `-L --ssl-no-revoke`（Windows schannel 吊销检查离线会 CRYPT_E_REVOCATION_OFFLINE）。
- 全量构建命令：`NO_PROXY=qifu.baidu.com,opendata.baidu.com,ispip.m27.tech ./build/ip2region.exe all`，约 20~45 分钟（看百度接口延迟），真实请求只有几千（缓存命中 99%+）。

## 自定义规则
- 文件 `data/custom/manual.txt`，格式：`起IP|止IP|国|省|市|区县|镇|ISP`（8 段）或 `CIDR|...`（7 段），**6 段区域串不能写少**，少了会被右补空导致 ISP 错位。
- 引用先 `merge` 再 `build -from txt`，然后 verify + sync + release。
- 规则支持嵌套（窄规则覆盖宽规则，geo.Apply 已修）。
