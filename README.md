# HomeIPHunter · 家宽猎手（原型 0.1.19）

> 原 FreeVPNGatePanel 原型，2026-12-06 改名为 HomeIPHunter · 家宽猎手；源码目录暂仍为 `~/workspace/FreeVPNGatePanel`，建仓时再迁移。

VPN Gate 一键家宽提取工具：打开就拉实时列表、按疑似住宅规则筛选、一键打包导出 .ovpn，
再导入 usque-app 链式代理（推荐，Windows + 安卓，手机电脑都能用）。软件本身不连 VPN、不装驱动。

# 📺 [视频教程：家宽猎手使用教程（YouTube）](https://www.youtube.com/watch?v=KiwIWhKgoAs)

> 状态：**已发布 v0.1.16**（GitHub Releases，Windows zip + 安卓 APK）。
> 未验证项：用户家宽能否拉到 VPN Gate 多路源、真机导入后能否连通、出口是否真住宅，
> 全部要在真机上测，本机 VM 测试不算数。

## 功能

- 多源兜底（0.1.3）：官方 https → 官方 http → jsdelivr 五端点（cdn/fastly/gcore/testingcf/quantil，优先用镜像 `latest.json` 的 `data_commit` 全 SHA 固定链接，失败回退 `@latest`）→ GitHub Raw（同 commit，`@latest` 时用 main 分支）；每源 8 秒超时，成功须至少 1 个带配置节点。镜像端点与 latest.json 格式已于 2026-12-06 用浏览器复核 vpngate-list-mirror README（schema_version=1、data_commit 全 40 位 SHA、Raw 同 commit 兜底）。
- 列表缓存（0.1.3）：拉成功后原始 CSV + 元数据落盘（`os.UserCacheDir()/FreeVPNGatePanel`，失败回退程序目录/cache，`FVG_CACHE_DIR` 可覆盖，写不了静默跳过）；启动先展示缓存（来源标 `cache:原源名`）再后台刷新；全源失败保留缓存并报 error + 数据年龄，面板超 30 分钟标黄。
- 筛选：`public-vpn` 官方大学集群一律排除；`^vpn\d{5,}` / `^vpnv\d+` 标「疑似住宅」（启发式，不保证真住宅）；排序不管协议、能连通优先（已握手 > 端口通未握手/未测出/未测 > 测不通 > 无配置，再按疑似住宅、JP/US/KR、Score 降序）；面板可筛国家/协议/数量/只看疑似住宅。
- 导出：修复版 .ovpn（`data-ciphers` 扩为 `AES-128-CBC:AES-256-GCM:AES-128-GCM`，`resolv=retry` 修为 `resolv-retry`）+ 原版 `.orig.ovpn`；一键打包能连通的前 6 个 zip（够数时不取测不通的）。
- 真握手探活（0.1.3 轻档）：发 OpenVPN Hard Reset 探针包（TCP/UDP 都测，并发 ≤8、单节点 ≤5 秒），收到 Server Reset 算「已握手」（协议层活着，不等于能转发流量）；TCP 连上无响应标「端口通未握手」；UDP 无响应标「未测出」（tls-auth 服务端会静默，不要当死节点）；TCP 连不上标「测不通」。约四成节点握手失败属正常，最终以导入实测为准。节点 ID 解析时定死不重编号，排序按当前连通结果动态调整，下载不错位。
- 按钮反馈（0.1.4）：点「筛选 / 重新拉取列表 / 一键打包」立刻禁用按钮防重复点并持续提示进度；筛选完提示显示个数，拉取完提示总数与已握手数，失败红字提示错误原文；打包用 fetch 下载 zip，提示能被看到。
- 获取列表动态文案（0.1.5）：没数据时按钮叫「获取列表」、有数据时叫「重新拉取列表」；首次打开自动拉取期间状态行显示「正在获取列表…」，拉源失败且无列表时提示先开代理再点「获取列表」。
- 面板：`127.0.0.1:8766`（环境变量 `FVG_LISTEN` 可改），无 confirm/alert，退出后台两步确认。
- 自动退出（0.1.19）：修切后台误退——浏览器把后台页面的心跳定时器节流到约 1 分钟才跳一次，5 秒超时会被误判为页面已关（实测：切后台后点筛选报「筛选失败」）。心跳超时改为 90 秒，关页面后最多 90 秒退出，刷新/切后台不再误退。
- 图标（0.1.16）：真正修掉安装器白框——根因是原图自带的柔和阴影在自适应前景里是一圈不透明的浅色像素（0.1.15 只改了旧式图标，安装器预览走的是自适应图标，所以没变）。重做图标素材：只保留橙色本体 + 白字，阴影圈抠掉（边缘内收 3px 再柔化），前景/旧式/.ico/favicon 全部换干净版，安装器模拟预览已确认无白框。
- 图标（0.1.15）：修安装器预览白框——安装器用的是旧式（非自适应）图标，四角透明 + 原图柔和阴影，在白底上一圈白框；旧式图标、.ico、favicon 改为橙底 #F1B173 不透明满幅，安装器预览也满幅橙色。自适应前景仍为 0.1.14 的中央 66dp 安全区版，不动。（事后验证：安装器预览实际走自适应图标，该改动未生效，白框根因在 0.1.16 才修掉。）
- 图标（0.1.14）：修 0.1.13 前景铺满整画布导致 MIUI 桌面裁掉宅顶和 HOMEBODY 的问题——前景图缩小到中央 66dp 安全区（432px 画布中占 264px），圆形/圆角方形遮罩下都完整居中；legacy mipmap 与 Windows 图标仍用满幅图，不受影响。
- 图标（0.1.13，用户指定图）：橙色渐变圆角「宅」+ HOMEBODY（用户发来的图裁切，绿底版作废）。安卓自适应图标（前景为该图 + 橙底 #F1B173）+ 各密度 legacy mipmap；面板 favicon（/favicon.ico）；Windows exe 图标由 icon.ico 经 rsrc 生成 rsrc_windows_amd64.syso 嵌入（icon-preview-512.png 为预览图）。
- 图标（0.1.12，已作废）：绿底白字「宅」，用户说太丑，0.1.13 已换成用户发的橙色图。
- 手机面板适配（0.1.11）：窄屏（≤720px）时节点列表由表格改为卡片式，一节点一张卡，按钮不小于 44px、字号不小于 14/15px，长链接可换行；宽屏保持表格不变。响应式通用，不按手机型号区分。
- 清除列表（0.1.10）：「复制打包链接」按钮与下方打包链接原文重复，改为「清除列表」（两步确认，清空内存列表并删磁盘缓存，代次防旧 refresh 回写）；打包链接原文保留可长按复制。
- 关闭页面自动退出（0.1.10，0.1.19 改为 90 秒）：面板开关（默认关，存 localStorage），打开时每 2 秒心跳，服务端约 90 秒无心跳自动退出；刷新页面恢复心跳不误退，关标签页/浏览器后自动停。
- 离线模式：`FVG_OFFLINE_CSV=路径` 时不联网，读本地 CSV（测试用）。

## 需要的软件（下载）

导出的 .ovpn 要导入下面软件使用（本工具本身不连 VPN）：

- **usque-app（推荐，Windows + 安卓）**：[GitHub 发布页](https://github.com/GeorgeXie2333/usque-app/releases)（Windows 下 windows-x64 的 exe，安卓下 APK；日常用正式版，测端点订阅可用 beta）。先连 WARP 再链式出口到家宽节点，手机电脑都能用，国内走这条。
- OpenVPN Connect（备选，**国内不建议使用**）：[官网下载页](http://openvpn.net/client/)（Windows 在官网下；安卓/iOS 在应用商店搜 OpenVPN Connect）。直连在国内基本连不上，关掉前置代理就不能用，仅适合海外网络或已有前置代理时。

## 更多家宽资源

- **freesub-v2 家宽专区**（免费订阅，量少但按真实出口 IP 严格筛选）：[项目](https://github.com/cheshi888/freesub-v2) ·
  [家宽 Clash](https://cdn.jsdelivr.net/gh/cheshi888/freesub-v2@main/output/residential-clash.yaml) ·
  [家宽 v2rayN](https://cdn.jsdelivr.net/gh/cheshi888/freesub-v2@main/output/residential.txt) ·
  [家宽 sing-box](https://cdn.jsdelivr.net/gh/cheshi888/freesub-v2@main/output/residential-singbox.json) ·
  [疑似家宽](https://cdn.jsdelivr.net/gh/cheshi888/freesub-v2@main/output/residential-suspected.txt)
- **付费住宅代理试用通道**（真家宽，额度小，注册前看清绑卡/自动续费条款）：
  Astro（astroproxy.com，100MB 免费、优惠码 WELCOME、不用绑卡、需手机验证）；
  TrueProxies（trueproxies.com，1 小时免费试用、不用绑卡）；
  Decodo（decodo.com，3 天 100MB、需银行卡验证）；
  Webshare（webshare.io，10 个免费代理不用绑卡，但主要是机房 IP）；
  DataImpulse（dataimpulse.com，$5/5GB 入门包永不过期，非免费）。
  以上为第三方服务，与本工具无合作关系，政策以官网为准。

## 本地构建

Windows 版（需要 Go 1.23+）：双击 `build.bat`，或在 Linux/macOS 跑 `./build.sh`（交叉编译），
产物 `dist/家宽猎手.exe`（build.bat 为 ASCII 名 `dist/HomeIPHunter.exe`；GUI 子系统，双击无黑窗口，自动开面板），
并打包为带版本号的 `HomeIPHunter-Windows-v<版本号>.zip`（版本号单一来源：`server.go` 的 version 字段去掉 `-prototype` 后缀；build.bat 的 VERSION 变量需与之保持一致）。
安卓交付名为 `HomeIPHunter-Android-v<版本号>-prototype.apk`（版本号取自 AndroidManifest 的 versionName）。交付文件名一律带版本号，避免下载目录出现重名文件。

安卓版：`cd android-app && ./build.sh`（需要 JDK 17、Android SDK、Go，无 Gradle 手工管线）。
签名钥匙只走环境变量 `KEYSTORE_FILE/KEYSTORE_PASS/KEY_PASS/KEY_ALIAS`，仓库里没有任何 keystore；
缺钥匙会明确报错。本轮原型 APK 用仓库外的 prototype keystore 签名；
**正式版签名钥匙等用户定，装正式版前需先卸载原型版。**

发版：`.github/workflows/release.yml` 已备好（推 `v*` 标签才跑，Windows+安卓同 Release），
本轮未触发，推送/打标签必须等用户批准。

## 风险提醒

VPN Gate 是志愿者免费节点：服务端保留约 2 周日志、无 kill switch、出口 IP 可能被标记。
不要登录银行/支付/重要账号；连上后先查出口 IP 再用；连不上 30 秒换下一个，不要死磕同一台。

## 测试（本机已跑）

- `go test ./...` 通过（分类、CSV 解析含逗号 Message、修复版导出）。
- 面板 JS 抽出 `node --check` 通过，且无 confirm/alert。
- Windows EXE 交叉编译成功（PE32+ GUI x86-64）。
- 离线 fixture 模式跑通 `/api/nodes`、`/api/ovpn`（含 remote/ca）、`/api/zip`。
- 安卓原型 APK 构建成功（aapt2/apksigner 校验通过，arm64-v8a）。

## 开源说明

本项目免费开源，仅供学习测试，禁止商业使用（出售、收费部署、广告变现都算商用），详见 [LICENSE](LICENSE)。欢迎二次开发，二次开发同样须遵守非商业条款。

## ⭐ Star History

[![Star History Chart](https://api.star-history.com/svg?repos=KJGX66F/HomeIPHunter&type=Date)](https://star-history.com/#KJGX66F/HomeIPHunter&Date)
