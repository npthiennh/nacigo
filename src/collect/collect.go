package collect

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"errors"
	"html"

	"github.com/npt218/nacigo/src/dbg"
)

var pre_url string
var prefix string

type MyJSON struct {
	ID      	int
	Name		string
	Link    	string
	Rendered	string
}

func init() {
	pre_url = read_env()

	prefix = "out/out_"

}

func read_env() string {
	f, _ := os.ReadFile("spec/info") // For read access.

	return string(f)
}

func Hello() {
	fmt.Printf("Collect start %s\n", pre_url)
}

func UnmarshalJSON(data []byte) ([]MyJSON, error) {
	var aux []struct {
		ID      int    `json:"id"`
		Link    string `json:"link"`
		Slug 	string `json:"slug"`
		Content struct{
			Rendered	string `json:"rendered"`
		}  `json:"content"`
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		dbg.Print(err)
		return nil, err
	}

	var result []MyJSON
	for _, item := range aux {
		result = append(result, MyJSON{
			ID:       item.ID,
			Link:     item.Link,
			Name: 	  item.Slug,
			Rendered: Save_html(item.Content.Rendered, item.Slug),
		})
	}

	return result, nil
}

func fetch_page(number int) ([]MyJSON, error, error) {
	var jpage []MyJSON

	url := fmt.Sprintf(pre_url + "%d", number)

	resp, err := http.Get(url)

	if err != nil {
		dbg.Print(err)
		return nil, nil, err
	}
	
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		dbg.Print(err)
		return nil, nil, err }

	jpage, err = UnmarshalJSON(body)

	if err != nil {
		var invalid struct {
			Code string `json:"code"`
		}

		if err := json.Unmarshal(body, &invalid); err != nil {
			dbg.Print(err)
			return nil, nil, err }

		return nil, errors.New("Finish!"), err
	}

	return jpage, nil, nil

}

func Save_html(rendered string, fileName string) string {
	res := html.UnescapeString(rendered)

	fileLink := "html/" + fileName + ".html"
	os.WriteFile(fileLink, []byte(res), 0777)

	return fileLink
}


func All() {
	var total []MyJSON
	page := 0
	i := 0
	id := 0

	for {
		page += 1
		Res, invalid, err := fetch_page(page)

		fmt.Printf("\rCrawl page: %d", page)
		if err != nil {
			if invalid != nil {
				fmt.Println(invalid)
				break
			}
			fmt.Println(err)
			dbg.Print(err)
			break
		}
		total = append(total, Res...)
		
		if i == 10 {
			//build data of 10 pages to a json
			data, err := json.Marshal(total)
			if err != nil { dbg.Print(err) }
			
			//write json of 10 pages to a file
			output := fmt.Sprintf(prefix + "%d.json", id)
			fmt.Println("\nWrite file ", output)

			if err := os.WriteFile(output, data, 0755); err != nil { dbg.Print(err) }

			//reset count and json data for new file; increase file id
			i = 0
			total = nil
			id += 1
		} else { i += 1 }
		
	}
	fmt.Println("Collect completed !!")
}
