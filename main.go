package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/term"

	"github.com/fatih/color"
	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
)

const FOLDER_FIXTURE_NAME = "arrays"
const FOLDER_RESULTS_NAME = "results"
const FOLDER_STRINGIFIED_NAME = "stringified"
const ARRAY_MIN_LENGTH = 1000
const ARRAY_MAX_LENGTH = 200_0000
const ARRAY_NUMBER = 16
const SEED1 = 0
const SEED2 = 0

var (
	cyan    = color.New(color.FgCyan)
	green   = color.New(color.FgGreen)
	yellow  = color.New(color.FgYellow)
	red     = color.New(color.FgRed)
	magenta = color.New(color.FgMagenta)
	white   = color.New(color.FgWhite)
	gray    = color.New(color.FgWhite, color.Faint)
)

const (
	INDENT      = "  "
	CMD_COL     = 22 // column where descriptions start (after indent + command name)
	FLAG_INDENT = "    "
)

func TermWidth() int {
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w < 40 {
		return 80
	}
	return w
}

func WrapText(s string, startCol int, maxWidth int) string {
	available := maxWidth - startCol
	if available < 20 {
		available = 20
	}

	words := strings.Fields(s)
	if len(words) == 0 {
		return ""
	}

	prefix := strings.Repeat(" ", startCol)
	var lines []string
	current := words[0]

	for _, w := range words[1:] {
		if len(current)+1+len(w) > available {
			lines = append(lines, current)
			current = w
		} else {
			current += " " + w
		}
	}
	lines = append(lines, current)

	var sb strings.Builder
	sb.WriteString(lines[0])
	for _, l := range lines[1:] {
		sb.WriteString("\n" + prefix + l)
	}
	return sb.String()
}

func HelpSection(title string) {
	fmt.Println()
	cyan.Println(title)
}

func HelpSubSection(title string) {
	cyan.Println(INDENT + title)
}

func HelpCmd(name, desc string) {
	w := TermWidth()
	label := INDENT + name
	yellow.Print(label)

	pad := CMD_COL - len(label)
	if pad < 1 {
		fmt.Println()
		fmt.Printf("%s%s\n", strings.Repeat(" ", CMD_COL), WrapText(desc, CMD_COL, w))
		return
	}

	fmt.Printf("%*s%s\n", pad, "", WrapText(desc, CMD_COL, w))

}

func HelpNote(text string) {
	w := TermWidth()
	fmt.Printf("%s%s\n", strings.Repeat(" ", CMD_COL), WrapText(text, CMD_COL, w))
}

func HelpText(text string) {
	w := TermWidth()
	label := INDENT
	fmt.Printf("%s%s\n", label, WrapText(text, len(label), w))
}

func HelpFlag(short, long, desc, fallback string) {
	w := TermWidth()
	label := fmt.Sprintf("%s%-6s %-10s", FLAG_INDENT, short, long)
	fmt.Print(label)

	full := desc
	if fallback != "" {
		full = desc + " " + color.MagentaString("(default: %s)", fallback)
	}

	pad := CMD_COL - len(label)
	if pad < 1 {
		pad = 1
	}

	fmt.Printf("%*s%s\n", pad, "", WrapText(full, CMD_COL, w))
}

func HelpFlagRequired(short, long, desc string) {
	label := fmt.Sprintf("%s%-6s %-10s", FLAG_INDENT, short, long)
	fmt.Print(label)

	full := desc + " " + color.RedString("(required)")
	pad := CMD_COL - len(label)
	if pad < 1 {
		pad = 1
	}

	fmt.Printf("%*s%s\n", pad, "", full)
}

func HelpExample(cmd string, args ...string) {
	magenta.Print(INDENT + "sortbench ")
	if len(args) == 0 {
		yellow.Println(cmd)
		return
	}

	yellow.Print(cmd + " ")
	last := args[len(args)-1]
	if len(last) > 0 && last[0] == '-' {
		gray.Println(last)
		return
	}

	green.Println(last)
}

func HelpPrint() {
	HelpSection("USAGE")
	fmt.Println(INDENT + "sortbench <command> [flags]")

	HelpSection("COMMANDS")
	HelpCmd("fixture", "Generate binary arrays of random uint64s. Arrays double in size, starting from min length. All sizes are powers of 2.")
	fmt.Println()
	HelpFlag("-f", "--folder", "Output folder", FOLDER_FIXTURE_NAME)
	HelpFlag("-s1", "--seed1", "First PCG seed", fmt.Sprint(SEED1))
	HelpFlag("-s2", "--seed2", "Second PCG seed", fmt.Sprint(SEED2))
	HelpFlag("-m", "--min", "Smallest array length", fmt.Sprint(ARRAY_MIN_LENGTH))
	HelpFlag("-M", "--max", "Largest array length", fmt.Sprint(ARRAY_MAX_LENGTH))
	HelpFlag("-n", "--count", "Number of arrays to generate", fmt.Sprint(ARRAY_NUMBER))

	HelpSection("SORTING")
	HelpText("Each sort command runs on all fixture arrays, saves results and timings.")
	HelpText("All sort commands share the same flags:")
	fmt.Println()
	HelpFlag("-s", "--src", "Source folder with arrays", FOLDER_FIXTURE_NAME)
	HelpFlag("-d", "--dest", "Destination for results", FOLDER_RESULTS_NAME)
	fmt.Println()

	HelpSubSection("Comparison sorts")
	HelpCmd("selection", "Selection sort")
	HelpCmd("double-selection", "Double selection sort")
	HelpCmd("insertion", "Insertion sort")
	HelpCmd("binary-insertion", "Binary insertion sort")
	HelpCmd("bubble", "Bubble sort")
	HelpCmd("shaker", "Cocktail shaker sort")
	HelpCmd("quick", "Quicksort")
	HelpCmd("merge", "Merge sort")
	HelpCmd("heap", "Heapsort")
	HelpCmd("comb", "Comb sort")
	HelpCmd("shell", "Shell sort")
	HelpCmd("pancake", "Pancake sort")
	fmt.Println()

	HelpSubSection("Non-comparison sorts")
	HelpCmd("radix-lsd", "Radix sort (LSD)")
	HelpCmd("radix-msd", "Radix sort (MSD)")
	HelpCmd("bucket", "Bucket sort")
	HelpCmd("counting", "Counting sort")
	fmt.Println()

	HelpSubSection("Unconventional sorts")
	HelpCmd("spaghetti", "Spaghetti sort")
	HelpCmd("gravity", "Gravity (bead) sort")
	HelpCmd("bogo", "Bogosort")
	fmt.Println()

	HelpSubSection("Batch")
	HelpCmd("all", "Run every sort algorithm")
	HelpCmd("only", "Run only the specified sort algorithms. Pass sort names as additional arguments.")

	HelpSection("GRAPHS")
	HelpText("Generate interactive HTML charts from benchmark results.")
	fmt.Println()
	HelpFlag("-d", "--dest", "Results folder to read", FOLDER_RESULTS_NAME)
	fmt.Println()
	HelpCmd("graph", "Chart all algorithms")
	HelpCmd("graph-single", "Chart one algorithm. Pass the algorithm name as an argument.")
	HelpCmd("graph-only", "Chart selected algorithms. Pass algorithm names as additional arguments.")

	HelpSection("UTILITIES")
	HelpCmd("stringify", "Convert a binary array file to human-readable text")
	HelpFlagRequired("-i", "--input", "Binary file to convert")
	HelpFlag("-o", "--output", "Output text file path", "<inputed name>")
	HelpFlag("-d", "--dest", "Destination for stringfied file", FOLDER_STRINGIFIED_NAME)

	HelpSection("EXAMPLES")
	HelpExample("fixture")
	HelpExample("fixture", "--seed1 42 --count 20")
	HelpExample("selection")
	HelpExample("quick", "--src myarrays --dest myresults")
	HelpExample("all")
	HelpExample("stringify", "--input arrays/32768 --output stringified/32768")
	HelpExample("only", "quick merge heap")
	HelpExample("graph")
	HelpExample("graph-single", "quick")
	HelpExample("graph-only", "quick merge heap")
}

func FlagPrars(args []string, long string, short string, fallback string) string {
	for i, a := range args {
		if (a == long || a == short) && i+1 < len(args) {
			return args[i+1]
		}
	}
	return fallback
}

func FlagUint64Parse(args []string, long string, short string, fallback uint64) uint64 {
	s := FlagPrars(args, long, short, "")
	if s == "" {
		return fallback
	}
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		red.Printf("Invalid value for %s: %s\n", long, s)
		os.Exit(1)
	}
	return v
}

func FlagIntParse(args []string, long string, short string, fallback int) int {
	s := FlagPrars(args, long, short, "")
	if s == "" {
		return fallback
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		red.Printf("Invalid value for %s: %s\n", long, s)
		os.Exit(1)
	}
	return v
}

type Progress struct {
	Current atomic.Int64
	Total   int64
	Unit    string
	T0      time.Time
	Done    chan struct{}
}

func ProgressStart(total int64, unit string) *Progress {
	p := &Progress{
		Total: total,
		Unit:  unit,
		T0:    time.Now(),
		Done:  make(chan struct{}),
	}

	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-p.Done:
				return
			case <-ticker.C:
				cur := p.Current.Load()
				pct := float64(cur) / float64(p.Total) * 100
				fmt.Printf("\r\033[K  %6.1f%%   %d / %d %s   %v",
					pct, cur, p.Total, p.Unit,
					time.Since(p.T0).Round(100*time.Millisecond))
			}
		}
	}()

	return p
}

func (p *Progress) Set(v int64) {
	p.Current.Store(v)
}

func (p *Progress) Stop() {
	close(p.Done)
	fmt.Printf("\r\033[K")
}

func BinaryFileLoad(path string) ([]uint64, error) {
	buf, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// NOTE: returned slice aliases buf's memory. Caller must copy before mutating.
	return unsafe.Slice((*uint64)(unsafe.Pointer(&buf[0])), len(buf)/8), nil
}

func FixtureGenerate(path string, rng *rand.Rand, length uint64) (genTime, writeTime time.Duration, err error) {
	tmp := path + ".tmp"

	f, err := os.Create(tmp)
	if err != nil {
		return 0, 0, err
	}

	// 8 MB chunk: large enough for disk throughput, small enough to never
	// pressure the page cache. The kernel flushes the previous chunk to
	// disk while we generate the next one — CPU and I/O overlap for free.
	const chunkElems = 1 << 20 // 1M uint64s = 8 MB
	chunk := make([]uint64, chunkElems)

	remaining := length
	for remaining > 0 {
		n := remaining
		if n > chunkElems {
			n = chunkElems
		}

		t0 := time.Now()
		for i := uint64(0); i < n; i++ {
			chunk[i] = rng.Uint64()
		}
		genTime += time.Since(t0)

		buf := unsafe.Slice((*byte)(unsafe.Pointer(&chunk[0])), n*8)
		t1 := time.Now()
		_, werr := f.Write(buf)
		writeTime += time.Since(t1)
		if werr != nil {
			f.Close()
			os.Remove(tmp)
			return genTime, writeTime, werr
		}

		remaining -= n
	}

	f.Close()
	os.Remove(path)
	return genTime, writeTime, os.Rename(tmp, path)
}

func FixtureCreate(folder string, seed1, seed2 uint64, minLen, maxLen uint64, count int) {
	rng := rand.New(rand.NewPCG(seed1, seed2))
	err := os.MkdirAll(folder, 0755)
	if err != nil {
		red.Println(err.Error())
		os.Exit(1)
	}

	fmt.Print("Creating ")
	yellow.Printf("%d", count)
	fmt.Print(" arrays in ")
	yellow.Printf("%s\n", folder)
	fmt.Print("Seeds: ")
	yellow.Printf("%d, %d", seed1, seed2)
	fmt.Print(" | Range: ")
	yellow.Printf("%d – %d\n\n", minLen, maxLen)

	width := len(strconv.Itoa(count))
	for i := range count {
		var n uint64
		if count == 1 {
			n = minLen
		} else {
			ratio := float64(maxLen) / float64(minLen)
			n = uint64(float64(minLen) * math.Pow(ratio, float64(i)/float64(count-1)))
		}

		gray.Printf("%*d/%d  ", width, i+1, count)
		fmt.Printf("%12d ", n)
		gray.Print("len")
		fmt.Printf("%8d MB  ", n*8/1024/1024)

		path := folder + "/" + strconv.FormatUint(n, 10)
		genTime, writeTime, err := FixtureGenerate(path, rng, n)
		if err != nil {
			red.Printf("error: %v\n", err)
			os.Exit(1)
		}

		total := genTime + writeTime
		fmt.Printf("\r\033[K")
		gray.Printf("%*d/%d  ", width, i+1, count)
		fmt.Printf("%12d ", n)
		gray.Print("len")
		fmt.Printf("%8d MB  ", n*8/1024/1024)
		yellow.Printf("%-8s", total.Round(time.Millisecond))
		gray.Printf("(gen %-5v + write %-5v)\n",
			genTime.Round(time.Millisecond),
			writeTime.Round(time.Millisecond))
	}
	fmt.Println()
	green.Println("Done.")
}

func PathsRead(folderName string) []string {
	files, err := os.ReadDir(folderName)
	if err != nil {
		red.Println(err.Error())
		os.Exit(1)
	}

	paths := make([]string, 0, len(files))
	for _, f := range files {
		if !f.IsDir() && filepath.Ext(f.Name()) == "" {
			paths = append(paths, folderName+"/"+f.Name())
		}
	}
	sort.Slice(paths, func(i, j int) bool {
		ni, _ := strconv.ParseUint(filepath.Base(paths[i]), 10, 64)
		nj, _ := strconv.ParseUint(filepath.Base(paths[j]), 10, 64)
		return ni < nj
	})
	return paths
}

func Stringify(input, output, dest string) {
	data, err := BinaryFileLoad(input)
	if err != nil {
		red.Println(err)
		os.Exit(1)
	}

	os.Mkdir(dest, 0755)
	outPath := filepath.Join(dest, output)
	f, err := os.Create(outPath)
	if err != nil {
		red.Println(err)
		os.Exit(1)
	}
	defer f.Close()

	total := len(data)
	cyan.Printf("Stringifying %s -> %s (%d entries)\n", input, outPath, total)

	prog := ProgressStart(int64(total), "entries")
	t0 := time.Now()

	const flushSize = 4 * 1024 * 1024 // 20 MB
	buf := make([]byte, 0, flushSize)
	for i, n := range data {
		buf = strconv.AppendUint(buf, n, 10)
		if i < total-1 {
			buf = append(buf, '\n')
		}
		if len(buf) >= flushSize {
			f.Write(buf)
			buf = buf[:0]
			prog.Set(int64(i + 1))
		}
	}
	if len(buf) > 0 {
		f.Write(buf)
	}

	prog.Stop()
	green.Printf("Done in %v\n", time.Since(t0).Round(time.Millisecond))
}

type SortFunc func([]uint64)

type SortEntry struct {
	Name string
	Fn   SortFunc
}

func SortSelection(arr []uint64) {
	for StartIndex, StartValue := range arr {
		MinIndex := StartIndex
		MinValue := StartValue

		for ScanIndex := range len(arr) - StartIndex {
			ScanIndex += StartIndex

			if MinValue > arr[ScanIndex] {
				MinIndex, MinValue = ScanIndex, arr[ScanIndex]
			}
		}

		arr[StartIndex], arr[MinIndex] = MinValue, StartValue
	}
}

func SortDoubleSelection(arr []uint64) {}
func SortInsertion(arr []uint64)       {}
func SortBinaryInsertion(arr []uint64) {}
func SortBubble(arr []uint64)          {}
func SortShaker(arr []uint64)          {}
func SortQuick(arr []uint64)           {}
func SortMerge(arr []uint64)           {}

type Heap struct {
	array []uint64
	size  int
}

func Parent(i int) int { return (i - 1) / 2 }
func Left(i int) int   { return 2*i + 1 }
func Right(i int) int  { return 2*i + 2 }

func (h *Heap) Heapify(i int) {
	for {
		l := Left(i)
		r := Right(i)
		largest := i

		if l < h.size && h.array[l] > h.array[largest] {
			largest = l
		}
		if r < h.size && h.array[r] > h.array[largest] {
			largest = r
		}
		if largest == i {
			return
		}

		h.array[i], h.array[largest] = h.array[largest], h.array[i]
		i = largest
	}
}

func (h *Heap) BuildHeap() {
	for i := h.size/2 - 1; i >= 0; i-- {
		h.Heapify(i)
	}
}

func SortHeap(array []uint64) {
	h := Heap{array: array, size: len(array)}
	h.BuildHeap()

	for i := h.size - 1; i > 0; i-- {
		h.array[0], h.array[i] = h.array[i], h.array[0]
		h.size--
		h.Heapify(0)
	}
}

func SortComb(arr []uint64)      {}
func SortShell(arr []uint64)     {}
func SortRadixLSD(arr []uint64)  {}
func SortRadixMSD(arr []uint64)  {}
func SortBucket(arr []uint64)    {}
func SortCounting(arr []uint64)  {}
func SortSpaghetti(arr []uint64) {}
func SortGravity(arr []uint64)   {}
func SortPancake(arr []uint64)   {}
func SortBogo(arr []uint64)      {}

var AllSorts = []SortEntry{
	{"selection", SortSelection},
	// {"double-selection", SortDoubleSelection},
	// {"insertion", SortInsertion},
	// {"binary-insertion", SortBinaryInsertion},
	// {"bubble", SortBubble},
	// {"shaker", SortShaker},
	// {"quick", SortQuick},
	// {"merge", SortMerge},
	{"heap", SortHeap},
	// {"comb", SortComb},
	// {"shell", SortShell},
	// {"pancake", SortPancake},
	// {"radix-lsd", SortRadixLSD},
	// {"radix-msd", SortRadixMSD},
	// {"bucket", SortBucket},
	// {"counting", SortCounting},
	// {"spaghetti", SortSpaghetti},
	// {"gravity", SortGravity},
	// {"bogo", SortBogo},
}

func FindSort(name string) *SortEntry {
	for i := range AllSorts {
		if AllSorts[i].Name == name {
			return &AllSorts[i]
		}
	}
	return nil
}

type BenchResult struct {
	Algorithm string
	Size      uint64
	Nanos     int64
}

func RunSort(entry *SortEntry, srcFolder string) []BenchResult {
	paths := PathsRead(srcFolder)
	results := make([]BenchResult, 0, len(paths))
	width := len(strconv.Itoa(len(paths)))

	cyan.Printf("\n--- %s ---\n", entry.Name)
	for pi, p := range paths {
		size := filepath.Base(p)

		gray.Printf(" [%*d/%d] ", width, pi+1, len(paths))
		fmt.Printf("n=%-12s ", size)
		yellow.Print("loading... ")

		original, err := BinaryFileLoad(p)
		if err != nil {
			red.Printf("Failed to load %s: %v\n", p, err)
			continue
		}

		data := make([]uint64, len(original))
		copy(data, original)

		fmt.Printf("\r\033[K")
		gray.Printf(" [%*d/%d] ", width, pi+1, len(paths))
		fmt.Printf("n=%-12s ", size)
		yellow.Print("sorting... ")

		t0 := time.Now()
		entry.Fn(data)
		elapsed := time.Since(t0)

		fmt.Printf("\r\033[K")
		gray.Printf(" [%*d/%d] ", width, pi+1, len(paths))
		fmt.Printf("n=%-12s ", size)
		yellow.Printf("%v\n", elapsed.Round(time.Microsecond))

		results = append(results, BenchResult{
			Algorithm: entry.Name,
			Size:      uint64(len(data)),
			Nanos:     elapsed.Nanoseconds(),
		})
	}
	green.Printf(" Done.\n")
	return results
}

func WriteCSV(destFolder string, results []BenchResult) error {
	if len(results) == 0 {
		return nil
	}

	os.Mkdir(destFolder, 0755)

	algoName := results[0].Algorithm
	path := filepath.Join(destFolder, algoName+".csv")
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	w.Write([]string{"algorithm", "size", "nanos"})
	for _, r := range results {
		w.Write([]string{
			r.Algorithm,
			strconv.FormatUint(r.Size, 10),
			strconv.FormatInt(r.Nanos, 10),
		})
	}
	w.Flush()

	color.Green(" Saved %s", path)
	return w.Error()
}

func RunAndSave(name, srcFolder, destFolder string) {
	entry := FindSort(name)
	if entry == nil {
		color.Red("Unknown algorithm: %s", name)
		os.Exit(1)
	}
	results := RunSort(entry, srcFolder)

	if err := WriteCSV(destFolder, results); err != nil {
		color.Red("CSV write error: %v", err)
		os.Exit(1)
	}
}

func RunMultiple(names []string, srcFolder, destFolder string) {
	for _, name := range names {
		RunAndSave(name, srcFolder, destFolder)
	}
}

func RunAll(srcFolder, destFolder string) {
	names := make([]string, len(AllSorts))
	for i := range AllSorts {
		names[i] = AllSorts[i].Name
	}
	RunMultiple(names, srcFolder, destFolder)
}

type AlgoData struct {
	Name  string
	Sizes []uint64
	Nanos []int64
}

func LoadResults(folder string) []AlgoData {
	entries, err := os.ReadDir(folder)
	if err != nil {
		color.Red("Cannot read %s: %v", folder, err)
		os.Exit(1)
	}

	var all []AlgoData
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".csv") {
			continue
		}
		path := filepath.Join(folder, e.Name())
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		records, err := csv.NewReader(f).ReadAll()
		f.Close()
		if err != nil || len(records) < 2 {
			continue
		}

		ad := AlgoData{Name: strings.TrimSuffix(e.Name(), ".csv")}
		for _, row := range records[1:] {
			if len(row) < 3 {
				continue
			}
			sz, _ := strconv.ParseUint(row[1], 10, 64)
			ns, _ := strconv.ParseInt(row[2], 10, 64)
			ad.Sizes = append(ad.Sizes, sz)
			ad.Nanos = append(ad.Nanos, ns)
		}
		if len(ad.Sizes) > 0 {
			all = append(all, ad)
		}
	}

	sort.Slice(all, func(i, j int) bool {
		return all[i].Name < all[j].Name
	})
	return all
}

func BuildXAxis(data []AlgoData) []string {
	seen := map[uint64]bool{}
	for _, ad := range data {
		for _, s := range ad.Sizes {
			seen[s] = true
		}
	}
	sizes := make([]uint64, 0, len(seen))
	for s := range seen {
		sizes = append(sizes, s)
	}
	sort.Slice(sizes, func(i, j int) bool { return sizes[i] < sizes[j] })

	labels := make([]string, len(sizes))
	for i, s := range sizes {
		if s >= 1_000_000 {
			labels[i] = fmt.Sprintf("%.1fM", float64(s)/1e6)
		} else if s >= 1_000 {
			labels[i] = fmt.Sprintf("%dK", s/1_000)
		} else {
			labels[i] = strconv.FormatUint(s, 10)
		}
	}
	return labels
}

func BuildSeries(ad AlgoData) []opts.LineData {
	items := make([]opts.LineData, len(ad.Nanos))
	for i, ns := range ad.Nanos {
		items[i] = opts.LineData{Value: float64(ns) / 1e6}
	}
	return items
}

func NewLine(title, subtitle string) *charts.Line {
	line := charts.NewLine()
	line.SetGlobalOptions(
		charts.WithTitleOpts(opts.Title{
			Title:    title,
			Subtitle: subtitle,
			Left:     "10px",
			Top:      "20px",
			TitleStyle: &opts.TextStyle{
				FontSize: 20,
			},
			SubtitleStyle: &opts.TextStyle{
				FontSize: 15,
			},
		}),
		charts.WithGridOpts(opts.Grid{
			Top:    "120px",
			Left:   "80px",
			Right:  "60px",
			Bottom: "100px",
		}),
		charts.WithYAxisOpts(opts.YAxis{
			SplitLine: &opts.SplitLine{Show: opts.Bool(true)},
		}),
		charts.WithTooltipOpts(opts.Tooltip{Show: opts.Bool(true), Trigger: "axis"}),
		charts.WithLegendOpts(opts.Legend{Show: opts.Bool(true), Top: "bottom"}),
		charts.WithInitializationOpts(opts.Initialization{
			Width:  "1200px",
			Height: "700px",
			Theme:  "dark",
		}),
	)
	return line
}

func AddSeries(line *charts.Line, data []AlgoData) {
	xAxis := BuildXAxis(data)
	line.SetXAxis(xAxis)
	for _, ad := range data {
		line.AddSeries(ad.Name, BuildSeries(ad),
			charts.WithLineChartOpts(opts.LineChart{
				Smooth:     opts.Bool(true),
				ShowSymbol: opts.Bool(true),
			}),
		)
	}
}

func WriteChart(line *charts.Line, path string) {
	f, err := os.Create(path)
	if err != nil {
		color.Red("Cannot create %s: %v", path, err)
		os.Exit(1)
	}
	defer f.Close()
	line.Render(f)
	color.Green("Chart written to %s", path)
}

func GraphSingle(folder, algoName string) {
	data := LoadResults(folder)
	for _, ad := range data {
		if ad.Name == algoName {
			line := NewLine(algoName, "time (ms) vs array size")
			AddSeries(line, []AlgoData{ad})
			WriteChart(line, filepath.Join(folder, algoName+".html"))
			return
		}
	}
	color.Red("No results found for %s", algoName)
	os.Exit(1)
}

func GraphAll(folder string) {
	data := LoadResults(folder)
	if len(data) == 0 {
		color.Red("No CSV results in %s", folder)
		os.Exit(1)
	}
	line := NewLine("All Sorting Algorithms", "time (ms) vs array size")
	AddSeries(line, data)
	WriteChart(line, filepath.Join(folder, "graph.html"))
}

func GraphOnly(folder string, names []string) {
	data := LoadResults(folder)
	wanted := map[string]bool{}
	for _, n := range names {
		wanted[n] = true
	}
	var filtered []AlgoData
	for _, ad := range data {
		if wanted[ad.Name] {
			filtered = append(filtered, ad)
		}
	}
	if len(filtered) == 0 {
		color.Red("None of the specified algorithms have results")
		os.Exit(1)
	}
	title := strings.Join(names, " vs ")
	line := NewLine(title, "time (ms) vs array size")
	AddSeries(line, filtered)
	WriteChart(line, filepath.Join(folder, "compare.html"))
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		HelpPrint()
		return
	}

	switch args[0] {
	case "fixture":
		folder := FlagPrars(args, "--folder", "-f", FOLDER_FIXTURE_NAME)
		seed1 := FlagUint64Parse(args, "--seed1", "-s1", SEED1)
		seed2 := FlagUint64Parse(args, "--seed2", "-s2", SEED2)
		minLen := FlagUint64Parse(args, "--min", "-m", ARRAY_MIN_LENGTH)
		count := FlagIntParse(args, "--count", "-n", ARRAY_NUMBER)
		maxLen := FlagUint64Parse(args, "--max", "-M", ARRAY_MAX_LENGTH)
		FixtureCreate(folder, seed1, seed2, minLen, maxLen, count)

	case "selection", "double-selection", "insertion", "binary-insertion",
		"bubble", "shaker", "quick", "merge", "heap", "comb", "shell",
		"pancake", "radix-lsd", "radix-msd", "bucket", "counting",
		"spaghetti", "gravity", "bogo":
		src := FlagPrars(args, "--src", "-s", FOLDER_FIXTURE_NAME)
		dest := FlagPrars(args, "--dest", "-d", FOLDER_RESULTS_NAME)
		RunAndSave(args[0], src, dest)

	case "only":
		src := FlagPrars(args, "--src", "-s", FOLDER_FIXTURE_NAME)
		dest := FlagPrars(args, "--dest", "-d", FOLDER_RESULTS_NAME)
		names := []string{}
		for _, a := range args[1:] {
			if len(a) > 0 && a[0] == '-' {
				break
			}
			names = append(names, a)
		}
		if len(names) == 0 {
			red.Println("'only' requires at least one algorithm name")
			os.Exit(1)
		}
		RunMultiple(names, src, dest)

	case "all":
		src := FlagPrars(args, "--src", "-s", FOLDER_FIXTURE_NAME)
		dest := FlagPrars(args, "--dest", "-d", FOLDER_RESULTS_NAME)
		red.Println("Running ALL algorithms. This will take a while.")
		RunAll(src, dest)

	case "graph":
		dest := FlagPrars(args, "--dest", "-d", FOLDER_RESULTS_NAME)
		GraphAll(dest)

	case "graph-only":
		dest := FlagPrars(args, "--dest", "-d", FOLDER_RESULTS_NAME)
		names := []string{}
		for _, a := range args[1:] {
			if len(a) > 0 && a[0] == '-' {
				break
			}
			names = append(names, a)
		}
		if len(names) == 0 {
			red.Println("'graph-only' requires at least one algorithm name")
			os.Exit(1)
		}
		GraphOnly(dest, names)

	case "graph-single":
		dest := FlagPrars(args, "--dest", "-d", FOLDER_RESULTS_NAME)
		if len(args) < 2 {
			red.Println("'graph-single' requires an algorithm name")
			os.Exit(1)
		}
		GraphSingle(dest, args[1])

	case "stringify":
		input := FlagPrars(args, "--input", "-i", "")
		if input == "" {
			red.Println("stringify requires --input and --output flags")
			fmt.Println()
			HelpPrint()
			os.Exit(1)
		}

		output := filepath.Base(input)
		outputStr := FlagPrars(args, "--output", "-o", "")
		if outputStr != "" {
			output = outputStr
		}

		dest := FlagPrars(args, "--dest", "-d", FOLDER_STRINGIFIED_NAME)
		Stringify(input, output, dest)

	default:
		red.Printf("Unknown command: %s\n\n", args[0])
		HelpPrint()
		os.Exit(1)
	}
}
