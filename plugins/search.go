package plugins


import (
	"bufio"
	"fmt"
	//"log"
	"os"
  "strings"
)


func Search( q string  ) ([]Plugin, error) {

  list := []Plugin{}

  path := index_file()

  file, err := os.Open(path)
	if err != nil {
		//log.Fatal(err)
    return list, err
	}

	defer file.Close() // Ensure the file closes when we are done

	// 2. Create a new scanner
	scanner := bufio.NewScanner(file)

	// 3. Iterate over each line
	for scanner.Scan() {

		line := scanner.Text() // Get the current line as a string

		fmt.Println(line)      // Process the line

    // 1. Split the line by spaces into a slice
		parts := strings.Fields(line)

		// 2. Safely check if we have at least 2 values before assigning
		if len(parts) >= 2 {
			name := parts[0]
			version := parts[1]
			// Process your variables
			//fmt.Printf("First: %s, Second: %s\n", first, second)
      meta, err := plugin_deploy(name,version)
      if err != nil {
        fmt.Printf("plugins.Search plugin_deploy(%s,%s) error: %s\n",name,version,err)
        continue
      }
      meta.Docfile = "" // we don't need documentation in search results
      if q == "all" {
        list = append(list,meta)
      } else if strings.Contains(strings.ToLower(meta.Name), strings.ToLower(meta.Name)) {
        list = append(list,meta)
      }
		} else {
			// Handle lines that don't have enough data
      fmt.Printf("plugins.Search broken index line: %s,%s, len: %s\n",line,len(parts))
    	continue
		}

	}

	// 4. Check for errors during scanning
	if err := scanner.Err(); err != nil {
		return list, err
	}

  return list, nil

}

/*
      if $name ~~ /<$q>/ {
      if %plg-meta<category>:exists && %plg-meta<category> ~~ /<$q>/ {
      if %plg-meta<url>:exists && %plg-meta<url> ~~ /<$q>/ {
*/
