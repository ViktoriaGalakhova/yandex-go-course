package yamlembed

import "strings"

type Foo struct {
	A string `yaml:"aa"`
	p int64  `yaml:"-"`
}

type Bar struct {
	I      int64    `yaml:"-"`
	B      string   `yaml:"b"`
	UpperB string   `yaml:"-"`
	OI     []string `yaml:"oi,omitempty"`
	F      []any    `yaml:"f,flow"`
}

type Baz struct {
	Foo `yaml:",inline"`
	Bar `yaml:",inline"`
}

func (b *Bar) UnmarshalYAML(unmarshal func(interface{}) error) error {
	type raw Bar
	var tmp raw
	if err := unmarshal(&tmp); err != nil {
		return err
	} else {
		tmp.UpperB = strings.ToUpper(tmp.B)
		*b = Bar(tmp)
		return nil
	}
}

func (b *Baz) UnmarshalYAML(unmarshal func(interface{}) error) error {
	var foo Foo
	var bar Bar
	if err := unmarshal(&foo); err != nil {
		return err
	} else if err := unmarshal(&bar); err != nil {
		return err
	} else {
		b.Foo = foo
		b.Bar = bar
		return nil
	}
}
