package NameMagisk

import (
	"os"
	"path/filepath"
)

type magiskFunc func()

func NewMagisk(DefaultFunc func()) *Magisk {
	return &Magisk{
		defaultFunc: DefaultFunc,
		funcmap:     make(map[string]magiskFunc),
	}
}

type Magisk struct {
	defaultFunc magiskFunc
	funcmap     map[string]magiskFunc
}

func (m *Magisk) Add(name string, f magiskFunc) {
	m.funcmap[name] = f
}

func (m *Magisk) Start() {
	executableName := filepath.Base(os.Args[0])

	function := m.funcmap[executableName]

	if function != nil {
		function()
	} else {
		m.defaultFunc()
	}
}
