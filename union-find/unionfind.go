package unionfind

type UF struct {
	Par map[int]int
	Ct  map[int]int
}

func NewUF() UF {
	par := make(map[int]int)
	// for i := 1; i <= n; i++ {
	// 	par[i] = i
	// }
	ct := make(map[int]int)
	// for i := 1; i <= n; i++ {
	// 	ct[i] = 1
	// }
	return UF{
		Par: par,
		Ct:  ct,
	}
}

func (u *UF) Union(x int, y int) {
	x = u.Find(x)
	y = u.Find(y)
	if x == y {
		return
	}
	if u.Ct[x] < u.Ct[y] {
		u.Par[x] = y
		u.Ct[y] += u.Ct[x]
	} else {
		u.Par[y] = x
		u.Ct[x] += u.Ct[y]
	}
}

func (u *UF) Find(x int) int {
	if u.Par[x] == 0 {
		u.Par[x] = x
		return x
	}
	if u.Par[x] == x {
		return x
	}
	u.Par[x] = u.Find(u.Par[x])

	return u.Par[x]
}

func (u *UF) Connected(x, y int) bool {
	if x == y {
		return true
	}
	return u.Find(x) == u.Find(y)
}
