package main

type StringWrapper struct {
	str []string
	by  func(p, q string) bool
}

func (sw StringWrapper) Len() int { // 重写 Len() 方法
	return len(sw.str)
}
func (sw StringWrapper) Swap(i, j int) { // 重写 Swap() 方法
	sw.str[i], sw.str[j] = sw.str[j], sw.str[i]
}
func (sw StringWrapper) Less(i, j int) bool { // 重写 Less() 方法
	return sw.by(sw.str[i], sw.str[j])
}
