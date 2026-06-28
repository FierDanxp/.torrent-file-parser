package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

// задается структура для парсера
type Parser struct {
	data []byte
	pos  int
}

// функция которая выбирает что конкретно парсить
func (p *Parser) Parse() (any, error) {
	if p.pos >= len(p.data) {
		return nil, fmt.Errorf("unexpected EOF")
	}
	switch p.data[p.pos] {
	case 'i':
		return p.parseInt()
	case 'l':
		return p.parseList()
	case 'd':
		return p.parseDict()
	default:
		if p.data[p.pos] >= '0' && p.data[p.pos] <= '9' {
			return p.parseString()
		}
		return nil, fmt.Errorf("unknown token: %c", p.data[p.pos])
	}
}
func (p *Parser) parseInt() (any, error) {
	p.pos++ //сдвигаем с определяющего символа "i"

	startpos := p.pos

	for p.data[p.pos] != 'e' {
		p.pos++
	}

	IntStr := string(p.data[startpos:p.pos])

	p.pos++ //сдвигаем с определяющего конец символа "e"

	num, err := strconv.Atoi(IntStr)
	//если возникла ошибка -> крашит
	if err != nil {
		return nil, err
	}

	return num, nil
}

func (p *Parser) parseList() (any, error) {
	p.pos++

	var result []any

	for p.data[p.pos] != 'e' {
		value, err := p.Parse()
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	p.pos++ //сдвигаем с определяющего конец симовола "e"
	return result, nil
}

func (p *Parser) parseDict() (any, error) {
	p.pos++

	result := map[string]any{}

	for p.data[p.pos] != 'e' {
		keyRaw, err := p.Parse()
		if err != nil {
			panic(err)
		}

		key, ok := keyRaw.(string)
		if !ok {
			return nil, fmt.Errorf("словарный ключ должен быть строкой")
		}

		value, err := p.Parse()
		if err != nil {
			return nil, err
		}

		result[key] = value
	}

	p.pos++

	return result, nil
}

func (p *Parser) parseString() (any, error) {
	startPos := p.pos

	for p.data[p.pos] != ':' {
		p.pos++
	}

	lenghtStr := string(p.data[startPos:p.pos])

	p.pos++

	lenght, err := strconv.Atoi(lenghtStr)
	if err != nil {
		return nil, err
	}

	startStr := p.pos
	p.pos += lenght

	return string(p.data[startStr:p.pos]), nil
}

func clean(obj any) any {
	switch v := obj.(type) {

	case map[string]any:
		res := map[string]any{}

		for k, val := range v {

			// выкидываем мусор
			if k == "pieces" {
				continue
			}

			res[k] = clean(val)
		}
		return res

	case []any:
		for i := range v {
			v[i] = clean(v[i])
		}
		return v

	default:
		return v
	}
}

var FileName string = "nothing"

func main() {
	if len(os.Args) > 1 {
		FileName = os.Args[1]
	} else {
		fmt.Println("Введите название файла .torrent")
		return
	}
	//читает файл
	data, err := os.ReadFile(FileName)
	//если ошибки при чтении были программа останавливается с ошибкой
	if err != nil {
		panic(fmt.Errorf("Ошибка при чтении файла: %w", err))
	}

	parser := &Parser{
		data: data,
	}

	value, err := parser.Parse()

	if err != nil {
		panic(err)
	}

	cleaned := clean(value)

	b, err := json.MarshalIndent(cleaned, "", "  ")
	if err != nil {
		panic(err)
	}

	fmt.Println(string(b))
}
