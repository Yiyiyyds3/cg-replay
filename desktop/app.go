// 绑定层：把 core 能力暴露给 React 前端（方案 B M2：事件网格卡墙）。
//
// 职责边界（docs/06 / 文稿 §红线）：本壳不做任何合成/解码/索引逻辑，
// 只做「桥 + 薄缓存」；封面是唯一派生物，只写 exe 同目录 covers/（DR-30）。
// conf 与 CLI（cmd/cgreplay）共用同目录的 cgreplay.conf：两边互通。
package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"ucgr/internal/adapter"
	"ucgr/internal/adapter/renpy"
	"ucgr/internal/adapter/rmmz"
	"ucgr/internal/adapter/unitycg"
	"ucgr/internal/catalog"
	"ucgr/internal/cover"
	"ucgr/internal/library"
	"ucgr/internal/registry"
)

// gameConvention 取一个游戏的扫描约定：
//
//	① 引擎默认约定（KiriKiri = 本作实测的 raw\data\scenario + cgrai*.ks + cgNN；
//	   scn = 9nine 的 raw\data\scn + main\cglist.csv + 1280×720）；
//	② 游戏根目录下的 `ucgr-convention.json` 覆盖（同引擎不同游戏的目录/命名差异
//	   **只改配置不改代码** —— 这就是「引擎适配一劳永逸」落地的关键）。
//
// 约定文件写坏了要报错（用户明确写了配置却写坏，静默忽略会让人以为配置生效了）。
// engineID 为空时按目录探测（老登记项 / 首次添加）。
func gameConvention(root, engineID string) (adapter.Convention, error) {
	if strings.TrimSpace(engineID) == "" {
		// 先用 library.DetectConvention（scn/nscripter/catsystem2/artemis/bgi/kirikiri），
		// 报错时退回本地 detectConvention（rmmz/unity）。
		_, conv, err := resolveGameConvention(root)
		if err == nil {
			return conv, nil
		}
		conv = detectConvention(root)
		file, exists, ferr := adapter.LoadConventionFile(root)
		if ferr != nil {
			return adapter.Convention{}, ferr
		}
		if exists {
			conv = file.Merge(conv)
		}
		if strings.EqualFold(conv.EngineID, "rmmz") {
			if dataDir, ok := rmmz.FindDataDir(root); ok {
				conv.ScenarioDir = dataDir
			}
		}
		if err := conv.Validate(); err != nil {
			return conv, err
		}
		return conv, nil
	}
	file, exists, err := adapter.LoadConventionFile(root)
	if err != nil {
		return adapter.Convention{}, err
	}
	// 约定文件里的引擎优先（它是用户/导出器明确写的）。
	if engineID == "" && exists && strings.TrimSpace(file.EngineID) != "" {
		engineID = file.EngineID
	}
	conv, ok := adapter.ConventionByEngine(engineID)
	if !ok {
		// 未指定引擎时按目录特征识别；都认不出再按 KiriKiri 试，
		// 真扫不出事件时上层会报错（不静默降级）。
		conv = detectConvention(root)
	}
	if exists {
		conv = file.Merge(conv)
	}
	conv.EngineID = strings.ToLower(strings.TrimSpace(engineID))
	// RPG Maker 的 data 目录有三种摆法（www/data、data、内嵌/data），
	// 登记表里只记了引擎，这里按实际结构校正，避免拿默认值去 stat 报错。
	if strings.EqualFold(conv.EngineID, "rmmz") {
		if dataDir, ok := rmmz.FindDataDir(root); ok {
			conv.ScenarioDir = dataDir
		}
	}
	// Ren'Py 的 game 目录同理（标准 root/game，整合包常套壳、大小写不定）。
	if strings.EqualFold(conv.EngineID, "renpy") {
		if gameDir, ok := renpy.FindGameDir(root); ok {
			conv.ScenarioDir = gameDir
		}
	}
	if err := conv.Validate(); err != nil {
		return conv, err
	}
	return conv, nil
}

// isExportedCGLibrary 报告 root 是否是导出器产出的 CG 库
// （tools/unity_cg_export.py：根下有 cg-index.json + cg/，没有剧本）。
func isExportedCGLibrary(root string) bool {
	st, err := os.Stat(filepath.Join(root, unitycg.IndexFile))
	return err == nil && !st.IsDir()
}

// detectConvention 按目录特征猜引擎约定（只认确定的结构，不乱猜）。
func detectConvention(root string) adapter.Convention {
	if dataDir, ok := rmmz.FindDataDir(root); ok {
		conv := adapter.DefaultRMMZ()
		conv.ScenarioDir = dataDir
		return conv
	}
	if isExportedCGLibrary(root) {
		return adapter.Convention{EngineID: "unity", ScenarioDir: "cg"}
	}
	if gameDir, ok := renpy.FindGameDir(root); ok {
		conv := adapter.DefaultRenPy()
		conv.ScenarioDir = gameDir
		return conv
	}
	return adapter.DefaultKiriKiri()
}

// resolveGameConvention 判定引擎并给出约定：约定文件的 engine_id 优先，
// 其次目录探测（library.DetectConvention）；目录里没有任何剧本时直接报
// 「还没解包 / 可能是其它引擎」，不再一律按 KiriKiri 处理。
func resolveGameConvention(root string) (string, adapter.Convention, error) {
	return library.DetectConvention(root)
}

// exeDir 返回 exe 所在目录（只读用途：如日志排查时告诉用户 exe 在哪）。
func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

// dataDirName data-dir.txt / 数据目录里固定放登记表的子目录名。
// 用户可把整个数据目录搬到任意位置：exe 同目录放一行路径的 data-dir.txt，
// 或设环境变量 UCGR_DATA_DIR；两者都不给才用默认（LOCALAPPDATA/APPDATA）。
const dataDirHintFile = "data-dir.txt"

// configuredDataDir 解析用户显式指定的数据目录：
// 1) 环境变量 UCGR_DATA_DIR（最高优先，方便临时切目录）
// 2) exe 同目录 data-dir.txt（一行路径，# 开头为注释）
// 返回空串表示未指定。
func configuredDataDir() string {
	if v := strings.TrimSpace(os.Getenv("UCGR_DATA_DIR")); v != "" {
		return v
	}
	b, err := os.ReadFile(filepath.Join(exeDir(), dataDirHintFile))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// 相对路径按 exe 目录解析，方便绿色版整包搬走。
		if !filepath.IsAbs(line) {
			line = filepath.Join(exeDir(), line)
		}
		return filepath.Clean(line)
	}
	return ""
}

// dataDir 返回**可写数据目录**（conf/games.json/libraries/covers/exports/
// catalog.db/errors.log 都落这里）：
// 优先 UCGR_DATA_DIR / data-dir.txt 指定的位置；都没有则 %LOCALAPPDATA%\cgreplay-ui，
// 再回退 %APPDATA%\cgreplay-ui，最后回退 exe 同目录（拿不到用户目录的老行为）。
// 副作用：确保目录存在（建不出来则回退 exeDir）。
func dataDir() string {
	if custom := configuredDataDir(); custom != "" {
		if err := os.MkdirAll(custom, 0o755); err == nil {
			return custom
		}
		return exeDir()
	}
	var base string
	switch {
	case os.Getenv("LOCALAPPDATA") != "":
		base = os.Getenv("LOCALAPPDATA")
	case os.Getenv("APPDATA") != "":
		base = os.Getenv("APPDATA")
	default:
		return exeDir()
	}
	dir := filepath.Join(base, "cgreplay-ui")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return exeDir()
	}
	return dir
}

// legacyDataNames 老版本（v0.2 及以前）落在 exe 同目录的数据文件。
var legacyDataFiles = []string{
	confName,
	registry.FileName,
	catalog.FileName,
	catalog.FileName + "-wal",
	catalog.FileName + "-shm",
	"errors.log",
}

// legacyDataDirs 老版本落在 exe 同目录的数据目录。
var legacyDataDirs = []string{"libraries", "covers", "exports"}

// migrateLegacyData 一次性把 from（老 exe 目录）里的既有数据搬到 to（dataDir）。
// 规则：目标已存在则不覆盖；**只搬不删**（老目录留着当备份——删用户数据
// 是不可逆操作，不符合本项目的静默原则）。from == to 或 from 没数据时no-op。
func migrateLegacyData(from, to string) {
	if from == to {
		return
	}
	if err := os.MkdirAll(to, 0o755); err != nil {
		return // 建不了目标：保持老路径行为，后续读写用 exeDir 回退
	}
	for _, name := range legacyDataFiles {
		copyIfAbsent(filepath.Join(from, name), filepath.Join(to, name))
	}
	for _, name := range legacyDataDirs {
		copyDirIfAbsent(filepath.Join(from, name), filepath.Join(to, name))
	}
}

// copyIfAbsent 目标不存在才复制（存在即跳过，不覆盖用户数据）。
func copyIfAbsent(src, dst string) {
	if src == dst {
		return
	}
	if _, err := os.Stat(dst); err == nil {
		return
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return // 源不存在（首次运行）或读不了：跳过
	}
	_ = os.WriteFile(dst, data, 0o644)
}

// copyDirIfAbsent 目标目录不存在才整目录复制（存在即跳过）。
func copyDirIfAbsent(src, dst string) {
	if src == dst {
		return
	}
	if _, err := os.Stat(dst); err == nil {
		return
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return // 源不存在：跳过
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return
	}
	for _, e := range entries {
		s, d := filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())
		if e.IsDir() {
			copyDirIfAbsent(s, d)
			continue
		}
		copyIfAbsent(s, d)
	}
}

// conf 记忆上次的选择，与 cmd/cgreplay 同格式（文件位置不同：
// GUI 在 dataDir()，CLI 在 exe 同目录——GUI 安装后 exe 目录不可写）。
type conf struct {
	Root    string `json:"root"`
	Library string `json:"library"`
	Auto    bool   `json:"auto"`
}

var confName = "cgreplay.conf"

// Conf 对外暴露的配置 DTO。
type Conf struct {
	Root        string `json:"root"`
	Library     string `json:"library"`
	Auto        bool   `json:"auto"`
	ConfMissing bool   `json:"conf_missing"`
}

// GameDTO 前端游戏切换器条目（与 internal/registry.Game 对齐）。
type GameDTO struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Root         string `json:"root"`
	Library      string `json:"library,omitempty"`
	Engine       string `json:"engine,omitempty"`
	AddedAt      string `json:"added_at"`
	LastPlayedAt string `json:"last_played_at,omitempty"`
}

// GamesDTO 游戏库清单。
type GamesDTO struct {
	Active string    `json:"active"`
	Games  []GameDTO `json:"games"`
}

// loadConf 读 dataDir conf；不存在返回零值 + missing 标记（不静默）。
func (a *App) loadConf() (conf, bool) {
	var c conf
	data, err := os.ReadFile(filepath.Join(dataDir(), confName))
	if err != nil {
		return c, false
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return c, false
	}
	return c, true
}

// saveConf 原子落盘。
func (a *App) saveConf(c conf) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(dataDir(), confName)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// GetConf 返回当前 conf（前端启动时调；missing 时提示选目录，FR-12 不静默）。
func (a *App) GetConf() (Conf, error) {
	c, ok := a.loadConf()
	return Conf{Root: c.Root, Library: c.Library, Auto: c.Auto, ConfMissing: !ok}, nil
}

// PickDirectory 弹系统目录选择框，返回绝对路径（用户取消返回 ""）。
func (a *App) PickDirectory() (string, error) {
	return wruntime.OpenDirectoryDialog(a.ctx, wruntime.OpenDialogOptions{
		Title: "选择游戏解包目录（含 raw\\data\\scenario 的那一层）",
	})
}

// registryPath 多游戏登记表路径（与 cgreplay.conf 同目录）。
func (a *App) registryPath() string { return registry.Path(dataDir()) }

// loadRegistry 读游戏登记表。首次运行（games.json 不存在）把旧版 conf
// 里的单根目录迁移成一条登记项；迁移只做一次，失败原样上抛。
func (a *App) loadRegistry(c conf) (*registry.Registry, error) {
	path := a.registryPath()
	reg, err := registry.Load(path)
	if err == nil {
		if reg.ActiveGame() == nil && len(reg.Games) > 0 {
			reg.Active = reg.Games[0].ID
		}
		return reg, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	reg = registry.New()
	if strings.TrimSpace(c.Root) != "" {
		if clean, cerr := registry.CleanRoot(c.Root); cerr == nil {
			// 老版本只有 KiriKiri：这里只校验根目录还在（引擎交由后续探测判定）。
			if _, serr := os.Stat(clean); serr == nil {
				libPath := strings.TrimSpace(c.Library)
				if libPath == "" {
					libPath = registry.LibraryPath(dataDir(), registry.IDFor(clean))
				}
				g, _ := reg.Ensure(clean, libPath)
				reg.Active = g.ID
			}
		}
	}
	if err := reg.Save(path); err != nil {
		return nil, err
	}
	return reg, nil
}

// activeGame 当前游戏；没有登记项时给出可操作的错误（不静默）。
func (a *App) activeGame(c conf) (*registry.Registry, *registry.Game, error) {
	reg, err := a.loadRegistry(c)
	if err != nil {
		return nil, nil, err
	}
	g := reg.ActiveGame()
	if g == nil {
		return nil, nil, fmt.Errorf("还没有游戏库，请先添加游戏解包目录")
	}
	return reg, g, nil
}

// syncActiveConf 把当前游戏写回 cgreplay.conf（CLI 版继续读同一份配置）。
func (a *App) syncActiveConf(g *registry.Game) error {
	c, _ := a.loadConf()
	if c.Root == g.Root && c.Library == g.Library {
		return nil
	}
	c.Root = g.Root
	c.Library = g.Library
	return a.saveConf(c)
}

// ListGames 游戏库清单（卡墙启动时调，前端据此渲染切换器）。
func (a *App) ListGames() (GamesDTO, error) {
	c, _ := a.loadConf()
	reg, err := a.loadRegistry(c)
	if err != nil {
		return GamesDTO{}, err
	}
	out := GamesDTO{Active: reg.Active, Games: make([]GameDTO, 0, len(reg.Games))}
	for _, g := range reg.Games {
		out.Games = append(out.Games, GameDTO{
			ID: g.ID, Title: g.Title, Root: g.Root, Library: g.Library,
			Engine: g.Engine, AddedAt: g.AddedAt, LastPlayedAt: g.LastPlayedAt,
		})
	}
	return out, nil
}

// SetRoot 兼容旧前端：等价于添加/切换游戏。
func (a *App) SetRoot(root string) (*library.Library, error) { return a.AddGame(root) }

// AddGame 登记并扫描一款游戏，设为当前游戏，返回事件库。
// 同一根目录重复添加只切换并重扫，不会产生重复登记。
func (a *App) AddGame(root string) (*library.Library, error) {
	clean, err := registry.CleanRoot(root)
	if err != nil {
		return nil, err
	}
	// 导出 CG 库特例：根下有 cg-index.json 就是导出器产物（engine=unity），
	// ScanUnity 自己按索引找 cg/ 素材，不需要剧本目录探测——直接 ScanWith。
	// 必须放在 resolveGameConvention 之前：DetectConvention 会对这种目录
	// 报「未知引擎 unity / 没找到剧本」，导出库就永远加不进来
	// （与 cmd/library-audit 的 conventionForEngine 特例同口径）。
	var conv adapter.Convention
	if isExportedCGLibrary(clean) {
		conv = adapter.Convention{EngineID: "unity", ScenarioDir: "cg"}
	} else {
		_, detected, cerr := resolveGameConvention(clean)
		if cerr != nil {
			return nil, fmt.Errorf(
				"%w（这不是可识别的游戏目录：需要含引擎特征——RPG Maker 的 www\\data 或 data、解包出的剧本树 raw\\data、*.xp3 等原作打包件，或含 cg-index.json 的导出 CG 库；也可以在根目录放 %s 手动指定）",
				cerr, adapter.ConventionFileName)
		}
		conv = detected
		if _, err := library.ResolveScenarioDir(clean, conv); err != nil {
			return nil, fmt.Errorf("%w（在其根目录放 %s 可指定自定义路径）", err, adapter.ConventionFileName)
		}
	}
	lib, err := library.ScanWith(clean, conv)
	if err != nil {
		return nil, err
	}
	// V3：导入即过滤——无空壳 CG 事件、只留特殊事件（与 CLI --validate 同口径），
	// GUI 里点开就是能播的事件，主人验收不再见到无有效帧的条目。
	lib.Validate(clean)
	if len(lib.CGs)+len(lib.Scenes)+len(lib.Chapters) == 0 {
		return nil, fmt.Errorf("没有识别到可回放事件（已按 %s 约定扫描 %s）", conv.EngineID, conv.ScenarioDir)
	}
	c, _ := a.loadConf()
	reg, err := a.loadRegistry(c)
	if err != nil {
		return nil, err
	}
	id := registry.IDFor(clean)
	libPath := registry.LibraryPath(dataDir(), id)
	if old := reg.Find(id); old != nil && strings.TrimSpace(old.Library) != "" {
		libPath = old.Library
	}
	g, _ := reg.Ensure(clean, libPath)
	// 登记时把识别出的引擎写回：OpenEvent 的分派与卡片展示都靠它。
	g.Engine = conv.EngineID
	reg.Active = g.ID
	if err := lib.Save(g.Library); err != nil {
		return nil, err
	}
	if err := reg.Save(a.registryPath()); err != nil {
		return nil, err
	}
	if err := a.syncActiveConf(g); err != nil {
		return nil, err
	}
	a.syncCatalog(g, lib)
	return lib, nil
}

// SetActiveGame 切换当前游戏（读该游戏自己的库清单；失效则重扫）。
func (a *App) SetActiveGame(id string) (*library.Library, error) {
	c, _ := a.loadConf()
	reg, err := a.loadRegistry(c)
	if err != nil {
		return nil, err
	}
	g := reg.Find(strings.TrimSpace(id))
	if g == nil {
		return nil, fmt.Errorf("游戏 %s 未登记", id)
	}
	conv, cerr := gameConvention(g.Root, g.Engine)
	if cerr != nil {
		return nil, cerr
	}
	if _, err := os.Stat(filepath.Join(g.Root, filepath.FromSlash(conv.ScenarioDir))); err != nil {
		return nil, fmt.Errorf("游戏「%s」根目录不可用：%w", g.Title, err)
	}
	if g.Library == "" {
		g.Library = registry.LibraryPath(dataDir(), g.ID)
	}
	lib, err := a.loadOrScanLib(g)
	if err != nil {
		return nil, err
	}
	reg.Active = g.ID
	reg.Touch(g.ID)
	if err := reg.Save(a.registryPath()); err != nil {
		return nil, err
	}
	if err := a.syncActiveConf(g); err != nil {
		return nil, err
	}
	a.syncCatalog(g, lib)
	return lib, nil
}

// GetLibrary 读当前游戏的库：有清单读清单，没有就扫描建库并落盘。
// 任何失败原样上抛给前端横幅（不静默降级）。
func (a *App) GetLibrary() (*library.Library, error) {
	c, _ := a.loadConf()
	reg, g, err := a.activeGame(c)
	if err != nil {
		return nil, err
	}
	if g.Library == "" {
		g.Library = registry.LibraryPath(dataDir(), g.ID)
		if err := reg.Save(a.registryPath()); err != nil {
			return nil, err
		}
	}
	lib, err := a.loadOrScanLib(g)
	if err != nil {
		return nil, err
	}
	if err := a.syncActiveConf(g); err != nil {
		return nil, err
	}
	a.syncCatalog(g, lib)
	return lib, nil
}

// Rescan 强制重扫当前游戏（网格刷新按钮/设置页用）。
func (a *App) Rescan() (*library.Library, error) {
	c, _ := a.loadConf()
	_, g, err := a.activeGame(c)
	if err != nil {
		return nil, err
	}
	conv, cerr := gameConvention(g.Root, g.Engine)
	if cerr != nil {
		return nil, cerr
	}
	g.Engine = conv.EngineID
	lib, err := library.ScanWith(g.Root, conv)
	if err != nil {
		return nil, err
	}
	// V3：重扫/打开时同样按有效性口径过滤（导入即净库）。
	lib.Validate(g.Root)
	if g.Library == "" {
		g.Library = registry.LibraryPath(dataDir(), g.ID)
	}
	if err := lib.Save(g.Library); err != nil {
		return nil, err
	}
	if err := a.syncActiveConf(g); err != nil {
		return nil, err
	}
	a.syncCatalog(g, lib)
	return lib, nil
}

// GetCover 事件卡封面（懒加载 + 版本化磁盘缓存 covers/<game>/<kind>_<id>_v2.png，
// 返回 data URL 交给 <img>）。CG/场景/段落共用内部 cover 包的时间轴采样：
// 沿事件取 12 帧评分，避开入场黑幕；全黑才回退静态图并盖「无有效画面」角标。
// 跨游戏视图（全部游戏卡片墙）用 GetCoverForGame 指定游戏。
func (a *App) GetCover(kind, id string) (string, error) {
	c, _ := a.loadConf()
	_, g, err := a.activeGame(c)
	if err != nil {
		return "", err
	}
	return a.coverForGame(g, kind, id)
}

// GetCoverForGame 与 GetCover 同逻辑，但按 gameID 路由（跨游戏卡片墙用）。
func (a *App) GetCoverForGame(gameID, kind, id string) (string, error) {
	c, _ := a.loadConf()
	reg, err := a.loadRegistry(c)
	if err != nil {
		return "", err
	}
	g := reg.Find(strings.TrimSpace(gameID))
	if g == nil {
		return "", fmt.Errorf("游戏 %s 未登记", gameID)
	}
	return a.coverForGame(g, kind, id)
}

// coverForGame 封面主逻辑：缓存目录按游戏分（不同游戏 CG 槽位会重名，如 cg017）。
func (a *App) coverForGame(g *registry.Game, kind, id string) (string, error) {
	// 游戏级封面：根目录的 cover.png（主界面截图），侧栏靠它分清是哪个游戏。
	// 只对 kind=game 生效——事件卡要用各自的首帧，不能全糊成一张图。
	if kind == "game" {
		if url, ok := readGameCover(g.Root); ok {
			return url, nil
		}
		return "", fmt.Errorf("游戏没有 cover.png（把主界面截图放进游戏目录即可）")
	}
	// 封面缓存按游戏分目录：不同游戏的 CG 槽位会重名（cg017）。
	dir := filepath.Join(dataDir(), "covers", safeName(g.ID))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := coverCachePath(dir, kind, id)
	if coverCacheUsable(path) {
		return coverDataURL(path)
	}

	// 同一张封面只让一个调用生成：卡片墙并发请求时不重复跑采样。
	unlock := lockCover(path)
	defer unlock()
	if coverCacheUsable(path) {
		return coverDataURL(path)
	}

	lib, err := a.loadOrScanLib(g)
	if err != nil {
		return "", err
	}
	src, meta, err := a.buildCover(g, lib, kind, id)
	if err != nil {
		return "", err
	}
	final := cover.CropFit(src, coverW, coverH)
	if !meta.Valid {
		cover.StampFallback(final)
	}
	if err := saveCoverPNGAtomic(final, path); err != nil {
		return "", err
	}
	// meta 写失败下次会重新生成；本次图片仍返回，不阻断卡片墙。
	_ = writeCoverMeta(path, meta)
	return coverDataURL(path)
}

func coverDataURL(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(data), nil
}

// loadOrScanLib 读该游戏的库清单，读不到（或 root 已变）就地扫描并回写。
func (a *App) loadOrScanLib(g *registry.Game) (*library.Library, error) {
	if g.Library != "" {
		// 版本不符（旧清单没有 has_video 等新字段）也要重扫，而不是原样复用。
		if lib, err := library.Load(g.Library); err == nil &&
			lib.Root == g.Root && lib.Schema == library.SchemaVersion {
			return lib, nil
		}
	}
	if strings.TrimSpace(g.Root) == "" {
		return nil, fmt.Errorf("游戏「%s」没有根目录", g.Title)
	}
	conv, cerr := gameConvention(g.Root, g.Engine)
	if cerr != nil {
		return nil, cerr
	}
	// 老登记项没有 engine 字段：探测结果回填，后续回放/索引才能走对适配器。
	if strings.TrimSpace(g.Engine) == "" {
		g.Engine = conv.EngineID
	}
	lib, err := library.ScanWith(g.Root, conv)
	if err != nil {
		return nil, err
	}
	// V3：重扫/打开时同样按有效性口径过滤（导入即净库）。
	lib.Validate(g.Root)
	if g.Library != "" {
		if err := lib.Save(g.Library); err != nil {
			return nil, err
		}
	}
	return lib, nil
}

// safeName 去掉路径分隔符，防封面缓存名穿目录。
func safeName(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			return '_'
		}
		return r
	}, s)
}

// SaveSpineThumb 前端把 Spine CG 的首帧（canvas 转 dataURL）存成缩略图。
// 文件已存在时直接返回（幂等）：封面只生成一次，之后都读缓存。
// 缓存路径与 GameCover 的 coverCachePath 同名同版本，并补写 meta，
// 否则 coverCacheUsable 不认，会再走一遍采样并报「无封面」。
func (a *App) SaveSpineThumb(gameID, id, dataURL string) error {
	g := a.gameByID(gameID)
	if g == nil {
		return fmt.Errorf("找不到游戏 %s", gameID)
	}
	dir := filepath.Join(dataDir(), "covers", safeName(g.ID))
	path := coverCachePath(dir, "scene", id)
	if coverCacheUsable(path) {
		return nil // 已有当前版本的缓存，不覆盖
	}
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(dataURL, prefix) {
		return fmt.Errorf("缩略图不是 PNG dataURL")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(dataURL, prefix))
	if err != nil {
		return fmt.Errorf("缩略图解码失败：%w", err)
	}
	if len(raw) == 0 {
		return fmt.Errorf("缩略图为空")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		return err
	}
	return writeCoverMeta(path, coverMeta{
		Version:   cover.Version,
		Algorithm: cover.Algorithm,
		Valid:     true,
		Source:    "spine-webgl",
	})
}

// gameByID 按注册表 id 找游戏。
func (a *App) gameByID(id string) *registry.Game {
	c, _ := a.loadConf()
	reg, err := a.loadRegistry(c)
	if err != nil {
		return nil
	}
	for i := range reg.Games {
		if reg.Games[i].ID == id {
			return &reg.Games[i]
		}
	}
	return nil
}

// readGameCover 读游戏根目录下的 cover.png（主界面截图）。
//
// 约定：导出目录里放一张 cover.png，卡片墙就用它当封面，不再按事件去生成。
// 没有就返回 false，交回原来的「按事件取首图」逻辑。
func readGameCover(root string) (string, bool) {
	if strings.TrimSpace(root) == "" {
		return "", false
	}
	data, err := os.ReadFile(filepath.Join(root, "cover.png"))
	if err != nil || len(data) == 0 {
		return "", false
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(data), true
}
