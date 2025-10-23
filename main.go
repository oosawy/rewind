package main

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"encoding/json"

	"github.com/oosawy/rewind/constants"
	flag "github.com/spf13/pflag"
)

var (
	search      string
	ignore      string
	historyPath string
	days        int
	limit       int
	minInterval int
	all         bool
)

type dirInfo struct {
	dirpath string
	info    os.FileInfo
}

type Entry struct {
	ID        string
	Source    string
	Timestamp int64
}

type HistoryData struct {
	DirPath  string
	Version  int
	Resource string
	Entries  []Entry
}

type entryInfo struct {
	dirpath  string
	resource string
}

func init() {
	flag.StringVar(&historyPath, "dir", constants.HistoryPath, "Path to VSCode history file")
	flag.StringVar(&ignore, "ignore", "", "Pattern to ignore (exclude) from results")
	flag.IntVar(&days, "days", 3, "Number of days to look back")
	flag.IntVar(&limit, "limit", 5, "Maximum number of directories to process")
	flag.IntVar(&minInterval, "interval", 30, "Minimum interval in minutes between history entries to show")
	flag.BoolVar(&all, "all", false, "Show all entries (including those whose original file still exists)")
}

func main() {
	flag.Parse()

	if historyPath == "" {
		fmt.Println("History path is not determined and set; please provide it via --dir option.")
		os.Exit(1)
	}

	if len(flag.Args()) > 0 {
		search = flag.Args()[0]
	}

	dirs, err := listdir(historyPath, days)
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}

	historyDatas := parseHistoryDirs(dirs)

	foundEntity := findFileDir(historyDatas)

	threshold := time.Now().AddDate(0, 0, days*-1).UnixMilli()
	now := time.Now()

	firstLine := true
	for _, p := range foundEntity {
		var matchedData *HistoryData
		for i := range historyDatas {
			if historyDatas[i].DirPath == p.dirpath {
				matchedData = &historyDatas[i]
				break
			}
		}
		if matchedData == nil {
			continue
		}

		entries := filterEntries(matchedData.Entries, threshold)
		displayLimit := len(entries)
		if len(foundEntity) > 1 && displayLimit > 10 {
			displayLimit = 10
		}

		shown := 0
		for i := 0; i < displayLimit && i < len(entries); i++ {
			e := entries[i]
			entryPath := path.Join(p.dirpath, e.ID)
			original := normalizePath(p.resource)

			if !all {
				_, err := os.Stat(original)
				if err == nil {
					continue
				}
			}

			if shown == 0 {
				if firstLine {
					firstLine = false
				} else {
					fmt.Print("\n\n")
				}
				fmt.Println(original)
			}

			t := time.UnixMilli(e.Timestamp)
			d := now.Sub(t)
			d = d - (d % time.Second)
			rel := d.String()
			fmt.Printf("    %-20s | %s | %s ago\n", entryPath, t.Format("2006-01-02 15:04:05"), rel)
			shown++
			if len(foundEntity) > 1 && shown >= 10 {
				fmt.Printf("      stripped; to show full history specify this single filepath; run\n      $ rewind %s\n", p.resource)
				break
			}
		}
	}
}

func listdir(historyPath string, days int) ([]dirInfo, error) {
	oneWeekAgo := time.Now().AddDate(0, 0, days*-1)
	var dirs []dirInfo
	err := filepath.Walk(historyPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if path == historyPath {
			return nil
		}
		if info.IsDir() && info.ModTime().After(oneWeekAgo) {
			dirs = append(dirs, dirInfo{dirpath: path, info: info})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(dirs, func(i, j int) bool {
		return dirs[i].info.ModTime().After(dirs[j].info.ModTime())
	})

	if limit > 0 && len(dirs) > limit {
		dirs = dirs[:limit]
	}

	return dirs, nil
}

func findFileDir(historyDatas []HistoryData) (matches []entryInfo) {
	matches = make([]entryInfo, 0, len(historyDatas))
	for _, data := range historyDatas {
		if ignore != "" {
			ign := strings.Contains(data.Resource, ignore)
			if !ign {
				var err error
				ign, err = filepath.Match(ignore, data.Resource)
				if err != nil {
					ign = false
				}
			}
			if ign {
				continue
			}
		}

		matched := strings.Contains(data.Resource, search)
		if !matched {
			var err error
			matched, err = filepath.Match(search, data.Resource)
			if err != nil {
				continue
			}
		}

		if matched {
			matches = append(matches, entryInfo{
				dirpath:  data.DirPath,
				resource: data.Resource,
			})
		}
	}
	return
}

func filterEntries(entries []Entry, threshold int64) []Entry {
	var results []Entry
	var lastTs int64 = 0

	for _, entry := range entries {
		if entry.Timestamp < threshold {
			continue
		}

		if minInterval > 0 && lastTs != 0 {
			interval := time.Duration(entry.Timestamp-lastTs) * time.Millisecond
			if interval < time.Duration(minInterval)*time.Minute {
				continue
			}
		}

		results = append(results, entry)
		lastTs = entry.Timestamp
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Timestamp > results[j].Timestamp
	})

	return results
}

func parseHistoryDirs(dirs []dirInfo) []HistoryData {
	var results []HistoryData
	for _, dir := range dirs {
		entriesPath := filepath.Join(dir.dirpath, "entries.json")
		f, err := os.Open(entriesPath)
		if err != nil {
			continue
		}

		var data struct {
			Version  int    `json:"version"`
			Resource string `json:"resource"`
			Entries  []struct {
				ID        string `json:"id"`
				Source    string `json:"source,omitempty"`
				Timestamp int64  `json:"timestamp"`
			} `json:"entries"`
		}
		dec := json.NewDecoder(f)
		err = dec.Decode(&data)
		f.Close()

		if err != nil {
			continue
		}

		entries := make([]Entry, 0, len(data.Entries))
		for _, e := range data.Entries {
			entries = append(entries, Entry{
				ID:        e.ID,
				Source:    e.Source,
				Timestamp: e.Timestamp,
			})
		}
		results = append(results, HistoryData{
			DirPath:  dir.dirpath,
			Version:  data.Version,
			Resource: data.Resource,
			Entries:  entries,
		})
	}
	return results
}

func normalizePath(p string) string {
	u, err := url.QueryUnescape(p)
	if err != nil {
		return p
	}
	url, err := url.Parse(u)
	if err != nil {
		return p
	}

	return url.Path
}
