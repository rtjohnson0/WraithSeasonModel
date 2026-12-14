package main

import "propsmodel/internal/v3"

func attachV3(site *Site, dir, date string) error {
	r, e := v3.ReportFor(dir, date)
	if e != nil {
		return e
	}
	site.V3 = &r
	return nil
}
