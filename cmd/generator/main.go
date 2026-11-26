// The generator writes the sample IN files described in README.md into exchange/inbound.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

const dir = "exchange/inbound"

type sample struct {
	fileID int
	body   string
}

func full(taskID int, number, customer, product string, quantity int) string {
	return fmt.Sprintf(`<delivery_task>
  <task_id>%d</task_id>
  <type>CREATE</type>
  <author>ivanova</author>
  <delivery>
    <number>%s</number>
    <customer>%s</customer>
    <address>ул. Хлебная, 1</address>
    <product>%s</product>
    <quantity>%d</quantity>
    <delivery_date>2026-12-01</delivery_date>
  </delivery>
</delivery_task>
`, taskID, number, customer, product, quantity)
}

func short(taskID int, kind, number, fields string) string {
	return fmt.Sprintf(`<delivery_task>
  <task_id>%d</task_id>
  <type>%s</type>
  <author>petrov</author>
  <delivery>
    <number>%s</number>%s
  </delivery>
</delivery_task>
`, taskID, kind, number, fields)
}

func main() {
	samples := []sample{
		{101, full(101, "D-1001", "Кафе «Утро»", "Багет", 40)},
		{102, full(102, "D-1002", "Школа № 5", "Булочка", 120)},
		{103, full(103, "D-1003", "Отель «Север»", "Круассан", 60)},
		{104, full(104, "D-1004", "Столовая № 2", "Хлеб ржаной", 80)},
		{105, short(105, "FREEZE", "D-1002", "")},
		{106, short(106, "CANCEL", "D-1003", "")},
		{107, short(107, "FREEZE", "D-1004", "")},
		{108, short(108, "UPDATE", "D-1004", "\n    <quantity>90</quantity>")},
		{109, short(109, "FREEZE", "D-1003", "")},
		{110, short(110, "UPDATE", "D-9999", "\n    <quantity>10</quantity>")},
		{111, full(101, "D-1001", "Кафе «Утро»", "Багет", 40)},
		{112, "<delivery_task><task_id>112</task_id>"},
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}
	for _, s := range samples {
		path := filepath.Join(dir, fmt.Sprintf("IN_%d_20261125.xml", s.fileID))
		if err := os.WriteFile(path+".part", []byte(s.body), 0o644); err != nil {
			log.Fatal(err)
		}
		if err := os.Rename(path+".part", path); err != nil {
			log.Fatal(err)
		}
	}
	log.Printf("%d files written to %s", len(samples), dir)
}
