package plugins

import (
	"bufio"
	"fmt"
	"os"
  "log"
  "os/exec"
  "errors"
  "encoding/json"
)

type Plugin struct {
	Name string         `json:"name"`
	Version string      `json:"version"`
	Index       string      
	Description string  `json:"description"`
	URL      string     `json:"url"`
  Category string     `json:"category"`
  Readme   string
  Docfile  string
  Date     string
}

func index_file() string {

	hdir, _ := os.UserHomeDir()

	return fmt.Sprintf("%s/repo/api/v1/index", hdir)

}

func cache_root() string {

	hdir, _ := os.UserHomeDir()

	return fmt.Sprintf("%s/.hub", hdir)

}

func plugins_cnt() (int, error) {

	filename := index_file()


  file, err := os.Open(filename)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	count := 0
	for scanner.Scan() {
		count++
	}

	if err := scanner.Err(); err != nil {
		return 0, err
	}

	return count, nil
}


func plugin_cache_dir ( name string, version string  ) string {

  return fmt.Sprintf("%s/%s/%s", cache_root(), name, version )

}

func plugin_repo_path(name string, version string) string {

  hdir, _ := os.UserHomeDir()

  return fmt.Sprintf("%s/repo/plugins/%s-v%s.tar.gz", hdir, name, version )

}

func PluginDeploy(name string, version string) (Plugin, error)  {

	meta := Plugin{}

  ppc := plugin_cache_dir(name, version)

  prp := plugin_repo_path(name, version)

   _, err := os.Stat(ppc);

  if errors.Is(err, os.ErrNotExist) {

    log.Printf("deploy %s to %s",prp,ppc)

    err = os.MkdirAll(ppc, 0755)

	  if err != nil {
		  log.Println("Error creating directories:", err)
		  return meta, err
	  }
    cmd := exec.Command(
      "tar",
      "-xzf",
      prp,
      "-C",
      ppc,
    )

    _, err := cmd.CombinedOutput() // Run the command and wait for completion

    if err != nil {
      return meta, err
    }
  } else if err != nil {
    return meta, err
  }

  path := fmt.Sprintf("%s/sparrow.json",ppc)

  fileBytes, err := os.ReadFile(path)

	if err != nil {
		//log.Fatalf("Error reading file: %v", err)
    return meta, err
	}

	err = json.Unmarshal(fileBytes, &meta)
	if err != nil {
		//log.Fatalf("Error parsing JSON: %v", err)
    return meta, err
	}

  meta.Index = version

  path = fmt.Sprintf("%s/README.md",ppc)

  _, err = os.Stat(path)

  if err == nil {

    readme, err := os.ReadFile(path); if err != nil { return meta, err }
    meta.Readme = string(readme)
    meta.Docfile = path

    fileInfo, err2 := os.Stat(path)

	  if err2 != nil {
		  return meta, err2
	  }

	  // 2. Get the modification time
	  modTime := fileInfo.ModTime()

	  // 3. Format using Go's reference time layout: "01/02/2006"
	  // This automatically zero-pads month (%02d), day (%02d), and uses a 4-digit year (%04d)
	  formattedTime := modTime.Format("01/02/2006")

	  meta.Date = formattedTime

  } else {
    return meta, err
  }


  return meta, nil
}
