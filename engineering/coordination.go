package engineering

// coordination is the syntax-preserving result of the shared enumeration
// parser.  Items remain in authored order.  Connector origins include the
// punctuation and word that joined adjacent items; Kind is the enclosing
// construct's semantic kind (for example, mandatory declarations or ordered
// short-circuit boolean composition).
type coordination[T any] struct {
	Items      []T
	Connectors []coordinationConnector
	Kind       string
	Origin     Origin
}

type coordinationConnector struct {
	Kind   string
	Origin Origin
	Comma  *Origin
}

type coordinationSpec struct {
	Permitted map[string]bool
	Kind      func(string) string
	Boundary  func(*parser) bool
	Context   string
}

// parseCoordination is deliberately token- and item-parser based.  It never
// splits or rewrites source text, so vocabulary phrases and nested item grammar
// consume their own connectors before this enclosing list sees a delimiter.
func parseCoordination[T any](p *parser, item func(*parser, bool) T, spec coordinationSpec) coordination[T] {
	start := p.pos
	out := coordination[T]{Items: []T{item(p, true)}}
	if p.err != nil {
		out.Origin = p.span(start)
		return out
	}
	connector := ""
	hadCommaItem := false
	for p.err == nil {
		separatorStart := p.pos
		comma := p.eat(",")
		var commaOrigin *Origin
		if comma {
			o := p.span(separatorStart)
			commaOrigin = &o
		}

		word := ""
		if p.matches("and") {
			word = "and"
		} else if p.matches("or") {
			word = "or"
		}
		if word != "" {
			wordStart := p.pos
			p.eat(word)
			if !spec.Permitted[word] {
				p.fail("syntax", spec.Context+" does not support '"+word+"' coordination", word, p.span(wordStart))
				break
			}
			if connector != "" && connector != word {
				p.fail("syntax", "mixed 'and' and 'or' coordination requires explicit grouping", word, p.span(wordStart))
				break
			}
			connector = word
			joined := p.span(separatorStart)
			out.Connectors = append(out.Connectors, coordinationConnector{Kind: word, Origin: joined, Comma: commaOrigin})
			before := p.pos
			out.Items = append(out.Items, item(p, false))
			if p.err == nil && p.pos == before {
				p.fail("syntax", spec.Context+" coordination is missing an item", p.tokens[p.pos].text, p.at())
			}
			continue
		}

		if !comma {
			break
		}
		// A construct delimiter (notably the comma after an If condition)
		// belongs to the enclosing parser when another complete item cannot
		// begin here. Probe without changing authoritative parser state.
		probe := *p
		before := probe.pos
		item(&probe, false)
		if (spec.Boundary != nil && spec.Boundary(p)) || probe.err != nil || probe.pos == before {
			p.pos = separatorStart
			break
		}
		hadCommaItem = true
		out.Connectors = append(out.Connectors, coordinationConnector{Origin: p.span(separatorStart), Comma: commaOrigin})
		out.Items = append(out.Items, item(p, false))
	}
	if p.err == nil && hadCommaItem && connector == "" {
		p.fail("syntax", "comma-separated "+spec.Context+" requires a final 'and' or 'or'", p.tokens[p.pos].text, p.at())
	}
	if connector != "" {
		for i := range out.Connectors {
			if out.Connectors[i].Kind == "" {
				out.Connectors[i].Kind = connector
			}
		}
		if spec.Kind != nil {
			out.Kind = spec.Kind(connector)
		} else {
			out.Kind = connector
		}
	}
	out.Origin = p.span(start)
	return out
}
