package indra

import (
	"bufio"
	"errors"
	"fmt"
	"go/scanner"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	loader "coderaiser/indra/engine_loader"
	runner "coderaiser/indra/engine_runner"
	"coderaiser/indra/internal/cache"
	"coderaiser/indra/internal/config"
	"coderaiser/indra/internal/declarative"
	"coderaiser/indra/internal/formatter"
	"coderaiser/indra/internal/formatter_progress_bar"
	"coderaiser/indra/internal/ruler"
	processor_go "coderaiser/indra/processor-go"
	"coderaiser/indra/types"
)

var (
	stdin  io.Reader = os.Stdin
	stderr io.Writer = os.Stderr
)

var ansiEscape = regexp.MustCompile("\x1b\\[[0-9;]*m")

var formatters = []string{"progress-bar", "dump", "json", "json-lines", "progress", "codeframe", "frame", "memory", "time", "stream"}

func Indra(registry []loader.PluginFuncs, args []string, w io.Writer) (result error) {
	raw := false
	defer func() {
		if reason := recover(); reason != nil {
			result = fail(ExitUnhandled, "%v", reason)
		}
		var exit ExitError
		if errors.As(result, &exit) {
			if raw {
				fmt.Fprintln(stderr, exit.Err)
				return
			}
			fmt.Fprintf(stderr, "🐊 %s\n", exit.Err)
		}
	}()

	o, err := parseOptions(args)
	raw = o.raw
	if err != nil {
		return err
	}
	return run(registry, o, w)
}

func run(registry []loader.PluginFuncs, o options, w io.Writer) error {
	if o.help {
		fmt.Fprint(w, loadUsage())
		return nil
	}
	if o.version {
		fmt.Fprintln(w, VersionLine())
		return nil
	}
	if o.interactive {
		name, err := chooseFormatter(w)
		if err != nil {
			return err
		}
		o.format = name
	}
	if o.format != "" && !slices.Contains(formatters, o.format) {
		return fail(ExitNoFormatter, "cannot find formatter %q", o.format)
	}
	if o.fix && o.ruler() {
		return fail(ExitRulerWithFix, "'--fix' cannot be used with ruler toggler ('--enable', '--disable')")
	}

	cfg, err := loadConfig(o)
	if err != nil {
		return fail(ExitInvalidConfig, "%w", err)
	}
	path := filepath.Join(cfg.Dir, config.Name)
	if o.match != "" {
		if err := ruler.Match(path, o.match); err != nil {
			return fail(ExitInvalidConfig, "--match: %w", err)
		}
		return nil
	}
	if len(o.enable) > 0 || len(o.disable) > 0 {
		err := errors.Join(ruler.Set(path, o.enable, "on"), ruler.Set(path, o.disable, "off"))
		if err != nil {
			return fail(ExitInvalidConfig, "%w", err)
		}
		if cfg, err = loadConfig(o); err != nil {
			return fail(ExitInvalidConfig, "%w", err)
		}
	}

	external, err := declarative.Load(append(slices.Clone(cfg.Rulesdir), o.rulesdir...))
	if err != nil {
		return fail(ExitInvalidConfig, "%w", err)
	}
	registry = append(slices.Clone(registry), external...)
	for i, transform := range o.transform {
		from, to, ok := strings.Cut(transform, "->")
		if !ok {
			return fail(ExitInvalidOption, "%w: --transform needs \"pattern -> replacement\"", ErrInvalidOption)
		}
		name := "transform-" + strconv.Itoa(i+1)
		replace := map[string]string{strings.TrimSpace(from): strings.TrimSpace(to)}
		registry = append(registry, loader.PluginFuncs{Name: name, Plugin: declarative.New("transform", replace)})
		o.plugins = append(o.plugins, name)
	}
	if err := runner.Validate(loadPlugins(registry, cfg.ToLoaderConfig())); err != nil {
		return fail(ExitInvalidConfig, "%w", err)
	}

	files := o.files
	var staged []string
	if o.staged {
		if staged, err = stagedFiles(); err != nil {
			return fail(ExitCannotLintStaged, "--staged: %w", err)
		}
		files = append(files, staged...)
	}
	if len(files) == 0 {
		if o.enableAll || o.disableAll {
			return fail(ExitRulerNoFiles, "`path` is missing for ruler toggler (`--enable-all`, `--disable-all`)")
		}
		return nil
	}

	for _, file := range files {
		if _, err := os.Stat(strings.TrimSuffix(file, "...")); err != nil {
			return fail(ExitNoFiles, "no files matching the pattern %q were found", file)
		}
	}

	found, err := lintFiles(registry, cfg, o, files, w)
	if o.enableAll || o.disableAll {
		value := "off"
		if o.enableAll {
			value = "on"
		}
		if err := ruler.Set(path, found, value); err != nil {
			return fail(ExitInvalidConfig, "%w", err)
		}
		return nil
	}
	if o.fix && len(staged) > 0 {
		if addErr := exec.Command("git", append([]string{"add", "--"}, staged...)...).Run(); addErr != nil {
			return fail(ExitStage, "cannot stage fixed files: %w", addErr)
		}
	}
	return err
}

func loadConfig(o options) (config.Config, error) {
	cfg := config.Bare()
	cfg.Dir, _ = filepath.Abs(".")
	if o.config {
		loaded, err := config.Load(".")
		if err != nil {
			return loaded, err
		}
		cfg = loaded
	}
	name := os.Getenv("INDRA_CONFIG_FILE")
	if name == "" {
		return cfg, nil
	}
	return config.Add(cfg, name)
}

func chooseFormatter(w io.Writer) (string, error) {
	for i, name := range formatters {
		fmt.Fprintf(w, "%d) %s\n", i+1, name)
	}
	fmt.Fprint(w, "formatter: ")
	line, _ := bufio.NewReader(stdin).ReadString('\n')
	number, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || number < 1 || number > len(formatters) {
		return "", fail(ExitInteractiveCancel, "interactive mode canceled")
	}
	return formatters[number-1], nil
}

func stagedFiles() ([]string, error) {
	root, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return nil, err
	}
	out, err := exec.Command("git", "diff", "--cached", "--name-only", "--diff-filter=ACMR", "-z").Output()
	if err != nil {
		return nil, err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	var files []string
	for _, name := range strings.Split(string(out), "\x00") {
		if !strings.HasSuffix(name, ".go") {
			continue
		}
		relative, err := filepath.Rel(cwd, filepath.Join(strings.TrimSpace(string(root)), name))
		if err != nil {
			return nil, err
		}
		files = append(files, relative)
	}
	return files, nil
}

func lintFiles(registry []loader.PluginFuncs, cfg config.Config, o options, files []string, w io.Writer) ([]string, error) {
	ignore := append(slices.Clone(config.DefaultIgnorePatterns), cfg.Ignore.Patterns...)
	formatter_progress_bar.Configure(formatter_progress_bar.Config{
		Color:    cfg.Progress.Color,
		MinCount: cfg.Progress.MinCount,
	})
	if !o.ci {
		os.Unsetenv("CI")
	}
	if isCI() {
		o.cache = false
	}

	rawFiles, dirs := processor_go.ResolveArgs(files)
	all := processor_go.CollectFiles(rawFiles, dirs, ignore)

	format := formatter.ChooseByName(o.format)
	store := openCache(cfg, o)
	timer := newTimer()
	names := append(slices.Clone(cfg.Plugins), o.plugins...)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	defer signal.Stop(stop)

	keys := map[string]string{}
	var found []string
	var result error
	filesWithIssues, errorsCount := 0, 0

	for i, filename := range all {
		select {
		case <-stop:
			return found, fail(ExitWasStop, "stopped")
		default:
		}
		items := loadPlugins(registry, configForFile(cfg, filename))
		if len(o.plugins) > 0 {
			items = filterPlugins(items, o.plugins)
		} else if len(names) > 0 || !o.config {
			items = filterPlugins(items, names)
		}
		for j := range items {
			if o.enableAll || o.disableAll {
				items[j].Msg = ""
			}
		}
		if os.Getenv("INDRA_DEBUG") != "" {
			fmt.Fprintf(os.Stderr, "indra: %s: %d rules\n", filename, len(items))
		}
		if isIgnored(cfg, filename) {
			items = nil
		}
		src, err := os.ReadFile(filename)
		if err != nil {
			return found, fail(ExitNoFiles, "%w", err)
		}
		key := cacheKey(cfg, o, filename, src, items, keys)
		places, cached := store.Get(key)
		if isIgnored(cfg, filename) {
			places, cached = nil, true
		}
		if !cached || o.fix && len(places) > 0 {
			opts := processor_go.Opt(items, o.fix).WithTrack(timer.track).WithFixCount(o.fixCount)
			places, err = processor_go.ProcessFile(filename, opts)
			var syntax scanner.ErrorList
			switch {
			case errors.As(err, &syntax):
				places = parserPlaces(syntax)
			case err != nil:
				return found, fail(ExitUnhandled, "%s: %w", filename, err)
			}
			if !o.fix || len(places) == 0 && !changed(filename, src) {
				store.Set(key, places)
			}
		}
		if len(places) > 0 {
			filesWithIssues++
			errorsCount += len(places)
			result = ErrLintFailed
		}
		for _, place := range places {
			if place.Rule != "parser" && !slices.Contains(found, place.Rule) {
				found = append(found, place.Rule)
			}
		}
		if o.enableAll || o.disableAll {
			continue
		}
		if out := format(filename, src, places, i, len(all), filesWithIssues, errorsCount); out != "" {
			if !isColor(w) {
				out = ansiEscape.ReplaceAllString(out, "")
			}
			fmt.Fprint(w, out)
		}
	}

	if err := store.Save(); err != nil && os.Getenv("INDRA_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "indra: cache: %v\n", err)
	}
	timer.report(os.Stderr)
	return found, result
}

func isCI() bool {
	ci := os.Getenv("CI")
	return ci == "1" || ci == "true"
}

func isColor(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("FORCE_COLOR") != "" {
		return true
	}
	file, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func isIgnored(cfg config.Config, filename string) bool {
	absolute, _ := filepath.Abs(filename)
	relative, err := filepath.Rel(cfg.Dir, absolute)
	return err == nil && config.IsIgnored(cfg.Ignore.Patterns, relative)
}

func changed(filename string, before []byte) bool {
	after, err := os.ReadFile(filename)
	return err != nil || string(after) != string(before)
}

func parserPlaces(list scanner.ErrorList) []types.Place {
	places := make([]types.Place, 0, len(list))
	for _, e := range list {
		places = append(places, types.Place{
			Rule:     "parser",
			Message:  e.Msg,
			Position: types.Position{Line: e.Pos.Line, Column: e.Pos.Column - 1},
		})
	}
	return places
}

func openCache(cfg config.Config, o options) *cache.Cache {
	if !o.cache || o.enableAll || o.disableAll {
		return nil
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return nil
	}
	return cache.Open(filepath.Join(dir, "indra", cache.Key(cfg.Dir)+".json"), o.fresh)
}

func cacheKey(cfg config.Config, o options, filename string, src []byte, items []runner.PluginItem, dirs map[string]string) string {
	parts := []string{Version(), filename, string(src), fmt.Sprint(cfg.Rules, cfg.Match, cfg.Plugins, o.transform, o.plugins, o.fixCount)}
	if executable, err := os.Executable(); err == nil {
		if info, err := os.Stat(executable); err == nil {
			parts = append(parts, fmt.Sprint(info.Size(), info.ModTime().UnixNano()))
		}
	}
	for _, item := range items {
		parts = append(parts, item.Rule)
		if replacer, ok := item.Plugin.(loader.ReplacerPlugin); ok {
			parts = append(parts, fmt.Sprint(replacer.Replace(), replacer.Exclude()))
		}
	}
	return cache.Key(append(parts, packageKey(filepath.Dir(filename), dirs))...)
}

func packageKey(dir string, dirs map[string]string) string {
	if key, ok := dirs[dir]; ok {
		return key
	}
	var parts []string
	siblings, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	for _, sibling := range siblings {
		data, _ := os.ReadFile(sibling)
		parts = append(parts, sibling, string(data))
	}
	dirs[dir] = cache.Key(parts...)
	return dirs[dir]
}

type timer map[string]time.Duration

func newTimer() timer { return timer{} }

func (t timer) track(rule string) func() {
	start := time.Now()
	return func() { t[rule] += time.Since(start) }
}

func (t timer) report(w io.Writer) {
	if os.Getenv("INDRA_TIME") == "" {
		return
	}
	rules := make([]string, 0, len(t))
	for rule := range t {
		rules = append(rules, rule)
	}
	slices.SortFunc(rules, func(a, b string) int { return int(t[b] - t[a]) })
	for _, rule := range rules {
		fmt.Fprintf(w, "%s: %s\n", rule, t[rule])
	}
}
