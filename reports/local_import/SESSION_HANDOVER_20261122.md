# UCGR 夜班交接文档（2026-11-22 · 新会话接手指南）

## 0. 一句话现状

UCGR V3 定版完成：**44 库 10,651 张特殊 CG**，57 个处理对象无一全放弃（54 全支持 + 3 部分支持），文本/音频已导入，验收三件套就绪，24 个提交全部推送，分支干净（dirty=0 ahead=0），等主人人工验收。

## 1. 项目是什么

- Go module `ucgr`：Unified CG Replay Library
- Wails v2 桌面 GUI（desktop/，产物 cgreplay-ui.exe）
- CLI `cmd/ucgr`（textdump 等子命令）
- 事件库 schema v3（internal/library）：Validate 链自动剔除无 Pages 的"无有效帧"CGEvent——主人要求的"无有效帧 CG 事件直接不要，只保留有效 CG"由这里强制保证
- 只收"特殊 CG"（场景图，非立绘/差分），数量以各库 cg-index.json（schema:1）为准

## 2. 仓库与分支地图

| 位置 | 分支 | 状态 |
|---|---|---|
| 主仓库 E:\Software_tools\DevSpace\Projects\Agent\Unified_CG_Replay_Library | agent/p0-untracked-import | 干净，最新 0c004a3 |
| 工作树 E:\...\Unified_CG_Replay_Library\.agents\worktrees\dsh-0f13c1bf-6649 | dsh-0f13c1bf-6649 | **今晚全部工作在此**，HEAD 14ecf2a，24 提交（4f3c725→14ecf2a）已推 origin |

合并回主线（**主人确认验收通过后**执行）：
```
# 在主仓库
git switch main
git merge dsh-0f13c1bf-6649 --no-ff
```
详细序列见工作树 reports/local_import/V3_HANDOFF.md。

## 3. 今晚完成的 24 个提交（时间线）

1. 4f3c725 feat(decrypt): RPG Maker 音频解密 .rpgmvo/.ogg_ 支持
2. 93039a2 docs: 同类项目四方向调研（40+ 项目）+ V3 验收与差异化文档
3. 4bffa06 feat: 事件库有效性过滤 + textdump 文本导出 + CG 库空帧拦截 + V3 批跑对账工具链
4. 75fdec6 fix: ucgr decode 支持 RPGMV/PNG/WebP（走 DecodeImage）
5. 8a8a54c fix: rmmz 场景口径 pictureLarge 把关 + GUI 三处扫描接入 Validate + SchemaVersion=3
6. 8a55cb3 feat: RPGMV 加密音频逐页还原解码（System.json 密钥 + 迭代走页）
7. cd8a14f docs: 对账终版刷新（junction 三游戏补齐）
8. 6f6f992 fix: audio 门面分派注释与 isRPGMVAudio 引用清理
9. 772cbf4 docs: 验收报告附终版审计节（build/vet/test/smoke 全绿）
10. 2f77645 feat: 音频 resolve 支持 rmmz 加密语音（www/audio 目录探测）
11. 1c8af17 docs: 事件 ID 唯一性三引擎抽检实证（零重复）
12. 7d1db66 docs: 四指标表补 CG 库总量与音频解码实证
13. 0f418ad docs: 最终支持口径定版（53 全支持 + 4 硬壳边界）
14. 1037989 feat: HOME 从硬壳救回（asar 提取 data/→tyrano 180 事件 + 1.3 万行文本），支持口径 53→54
15. 29cf2bb docs: 硬壳认知修正——TouchSim/女王X 为标准 Electron JS 自研引擎
16. 860eed4 docs: 逐游戏对照卡入库（53 游戏预期事件数）
17. fc0d6b9 docs: 交接页附守夜巡检记录（交付物完整性终检全绿）
18. de0f122 docs: 交接页附合并建议
19. 2c79c4d docs: rmmz 231 独立核验尝试记录（Python 侧未通已停，三重保证维持）
20. ca559b5 feat: textdump 增 js-bundle 分支（女王X 13691 / TouchSim 26 条）
21. 61bbd49 feat: js-bundle 提取加 \\uXXXX 解码预处理
22. 355585f feat: js-bundle 加引号字符串分支（TouchSim 26→87、女王X 13691→25612）
23. cb0a233 docs: CG 总量终版 43 库 9232
24. 14ecf2a docs: CG 总量最终 44 库 10651——光辉 carved 1419 入库，57 处理对象无一全放弃

## 4. 验收入口（主人直接用）

主仓库 bin\ 三件套：
- `bin\cgreplay-ui.exe`（2026-11-22 01:55 build，与工作树 desktop\build\bin\ 同步）
- `bin\验收指南.txt`（02:39）
- `bin\逐游戏对照卡.txt`（02:42，53 游戏预期 CG 事件数）

音频样本：
- D:\UCGR_Work\audio\光辉的少女们\（5 个明文 ogg）
- D:\UCGR_Work\audio\妹神官（牛）\bgm\（3 个 RPGMV 解密成果）

注意：工作树 bin\ 是 11/21 的 CLI 旧四件（ucgr.exe / review-prescreen.exe / spike-a.exe / unpack_all.exe），验收 GUI 请用主仓库 bin\ 那份。

## 5. 支持口径（57 处理对象）

- **54 全支持**（含 HOME 从硬壳救回）
- **3 部分支持**：
  - 女王X：CG 522（D:\UCGR_Work\portraits\女王X_scenes）+ 文本 25,612 条（text\女王X_extract）；无事件回放——标准 Electron JS 自研引擎，JS 适配器列 P2
  - TouchSim：CG 9（portraits\TouchSim_gallery）+ 文本 87 条（text\TouchSim_extract）；同上
  - 光辉的少女们：CG 1,419（portraits\光辉的少女们_carved，源自 D:\UCGR_Work\tyrano\光辉的少女们\_carved）+ 明文 ogg 音频；文本硬边界——scenario .bin 多字节加密（单字节 XOR 攻击无候选），且无 .ks
- 事件 ID 唯一性三引擎抽检零重复

## 6. 报告地图（工作树 reports\local_import\）

- V3_ACCEPTANCE.md：终版审计 + 指标（43 库 9,232 → 44 库 10,651；build/vet/test/smoke 全绿）
- V3_HANDOFF.md：修复预设表 + 合并回 main 操作序列
- V3_DIFFERENTIATION.md / V3_PLAN.md：同类 40+ 项目调研与差异化定位
- 00_entrypoint.md / 01_inventory.md / 02_dedup.md / SUMMARY.md / failed.md / suspect*.md
- data\ 子目录被 gitignore:166 忽略（逐游戏对照卡副本在里面），新增文件进那里要 `git add -f`

## 7. 验收反馈 → 修复预设（5 种）

| 主人反馈 | 动作 |
|---|---|
| 某游戏 CG 数偏少 | pictureLarge 误杀 → 放宽重扫该游戏 |
| CG 数偏多 | 立绘/差分混入 → 加排除名单重扫 |
| 图白屏 | decode 路由 → 检查 image decode 分派（RPGMV/PNG/WebP 已支持） |
| 音频不响 | resolve dirs → audio_windows.go 的 www/audio/{bgm,bgs,me,voice,se} |
| 文本缺失 | textdump 引擎分支 → cmd/ucgr/textdump.go（kirikiri/rmmz/artemis/js-bundle 四分支） |

流程：定位 → 修 → build+test → 单游戏重扫 → 逐游戏对照卡更新 → commit+push（中文提交信息）。

## 8. 目标与收尾条件

- goal-b018e377-889d-44cc-87ef-39b1d3974230（active）：**等主人人工验收**
- 主人确认验收通过 → update_goal complete → 执行第 2 节合并序列
- 有反馈 → 第 7 节预设流程逐条处理

## 9. 红线与环境坑（新会话必读）

1. **E:\Personal_entertainment\ 严格只读**；产物只写 D:\UCGR_Work\ 与 repo reports\
2. 中文提交信息；不用 --force
3. run_code 内 fs.writeFileSync 可能丢写 → 写文件用 tools.write
4. pwsh 命令串拼接时避免裸标识符（如 strconv），用字符串拼接（"'a' + var"）
5. DSH 文件策略 danger-full-access、审批关闭，不要请求 sandbox_permissions
6. 光辉 .bin 加密是硬边界，主人不开口不碰
7. CG 库数量以 cg-index.json 为准，别用文件树目测
8. rmmz 侧 Python 独立核验尝试 231 次未通，已停——三重保证（扫描器 pictureLarge + GUI Validate + schema v3）维持

## 10. D:\UCGR_Work 资产索引

- portraits\：女王X_scenes(522)、TouchSim_gallery(9)、光辉的少女们_carved(1419)、魔剣士レーヴェ、wuxian（旧库）
- text\：女王X_extract(25,612)、TouchSim_extract(87)、HOME_extract、各游戏文本工作目录
- audio\：光辉的少女们(5 ogg)、妹神官（牛）\bgm(3 解密)
- tyrano\光辉的少女们\_carved：carved 图源

—— 交接完毕。新会话从第 4 节验收入口 / 第 8 节收尾条件接手即可。
