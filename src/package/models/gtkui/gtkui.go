package gtkui

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
)

type GtkUI struct {
	Requires Requires `xml:"requires"`
	Objects  []Object `xml:"object"`
}

type Requires struct {
	Lib     string `xml:"lib,attr"`
	Version string `xml:"version,attr"`
}

type Object struct {
	Class      string     `xml:"class,attr"`
	ID         string     `xml:"id,attr,omitempty"`
	Properties []Property `xml:"property"`
	Children   []Child    `xml:"child"`
}

type Child struct {
	Type   string `xml:"type,attr,omitempty"`
	Object Object `xml:"object"`
}

type Property struct {
	Name         string `xml:"name,attr"`
	Translatable string `xml:"translatable,attr,omitempty"`
	InnerXML     string `xml:",innerxml"`
}

func (g *GtkUI) Unmarshal(content []byte) error {
	return xml.Unmarshal(content, g)
}

func (g *GtkUI) Marshal() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	buf.WriteString("<interface>\n")

	if g.Requires.Lib != "" {
		buf.WriteString(fmt.Sprintf(`  <requires lib="%s" version="%s"/>%s`,
			g.Requires.Lib, g.Requires.Version, "\n"))
	}

	for _, obj := range g.Objects {
		encodeObject(&buf, obj, 0, false, "")
	}

	buf.WriteString("</interface>\n")

	return buf.Bytes(), nil
}

func encodeObject(buf *bytes.Buffer, obj Object, indent int, isChild bool, childType string) {
	prefix := strings.Repeat("  ", indent)

	if isChild {
		childAttrs := ""
		if childType != "" {
			childAttrs = fmt.Sprintf(` type="%s"`, childType)
		}
		buf.WriteString(prefix + fmt.Sprintf("<child%s>\n", childAttrs))
		prefix = strings.Repeat("  ", indent+1)
	}

	attrs := []string{fmt.Sprintf(`class="%s"`, obj.Class)}
	if obj.ID != "" {
		attrs = append(attrs, fmt.Sprintf(`id="%s"`, obj.ID))
	}

	buf.WriteString(prefix + "<object " + strings.Join(attrs, " ") + ">\n")

	for _, prop := range obj.Properties {
		encodeProperty(buf, prop, indent+1)
	}

	for _, child := range obj.Children {
		encodeObject(buf, child.Object, indent+1, true, child.Type)
	}

	buf.WriteString(prefix + "</object>\n")

	if isChild {
		buf.WriteString(strings.Repeat("  ", indent) + "</child>\n")
	}
}

func encodeProperty(buf *bytes.Buffer, prop Property, indent int) {
	prefix := strings.Repeat("  ", indent)

	attrs := []string{fmt.Sprintf(`name="%s"`, prop.Name)}
	if prop.Translatable != "" {
		attrs = append(attrs, fmt.Sprintf(`translatable="%s"`, prop.Translatable))
	}

	inner := strings.TrimSpace(prop.InnerXML)
	if inner == "" {
		buf.WriteString(prefix + "<property " + strings.Join(attrs, " ") + "/>\n")
	} else if strings.HasPrefix(inner, "<object") {
		buf.WriteString(prefix + "<property " + strings.Join(attrs, " ") + ">\n")
		buf.WriteString(prefix + "  " + inner + "\n")
		buf.WriteString(prefix + "</property>\n")
	} else {
		buf.WriteString(prefix + "<property " + strings.Join(attrs, " ") + ">")
		buf.WriteString(inner)
		buf.WriteString("</property>\n")
	}
}

func Unmarshal(data []byte, v interface{}) error {
	return xml.Unmarshal(data, v)
}

func init() {
	_ = fmt.Sprint("")
}
