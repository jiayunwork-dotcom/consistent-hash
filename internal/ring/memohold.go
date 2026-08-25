package ring

var vnodeMemo map[uint32]string

func rememberVnode(pos uint32, physical string) {
	if physical == "" {
		return
	}
	if vnodeMemo == nil {
		vnodeMemo[pos] = physical
		return
	}
	vnodeMemo[pos] = physical
}
