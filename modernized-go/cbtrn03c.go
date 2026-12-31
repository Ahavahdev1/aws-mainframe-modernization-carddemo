package main

import (
    "fmt"
    "math"
    "math/big"
    "os"
    "reflect"
    "sort"
    "strconv"
    "strings"
    "time"
)

var (
    _ = fmt.Sprint
    _ = math.Abs
    _ = os.ReadFile
    _ = big.NewRat
    _ = reflect.ValueOf
    _ = sort.Strings
    _ = strconv.Atoi
    _ = strings.TrimSpace
    _ = time.Now
)

type CobolModFunc func(args ...interface{})

var cobolRegistry = map[string]CobolModFunc{}

func cobolRegister(name string, fn CobolModFunc) {
    cobolRegistry[strings.ToUpper(name)] = fn
}

func cobolMod(a, b int64) int64 {
    if b == 0 { return 0 }
    r := a % b
    if r < 0 && b > 0 { r += b }
    return r
}
func cobolAbs(a int64) int64 { if a < 0 { return -a }; return a }
func cobolMax(a, b int64) int64 { if a > b { return a }; return b }
func cobolMin(a, b int64) int64 { if a < b { return a }; return b }
func cobolIdx(i int64, n int) int {
    if n <= 0 { return 0 }
    if i < 1 { return 0 }
    idx := int(i - 1)
    if idx >= n { return n - 1 }
    return idx
}
func cobolSubstr(s string, start, length int64) string {
    st := int(start) - 1
    if st < 0 { st = 0 }
    if st >= len(s) { return "" }
    if length <= 0 { return s[st:] }
    end := st + int(length)
    if end > len(s) { end = len(s) }
    return s[st:end]
}
func cobolNumval(s string) int64 {
    v, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
    return v
}
func cobolIsNumeric(v interface{}) bool {
    switch x := v.(type) {
    case int64:
        return true
    case string:
        t := strings.TrimSpace(x)
        if t == "" { return false }
        _, err := strconv.ParseInt(t, 10, 64)
        return err == nil
    }
    return false
}
func cobolCurrentDate() string { return time.Now().Format("2006010215040500") }
func cobolDateAddDays(curDate int64, daysToAdd int64, holidays ...int64) int64 {
    t, err := time.Parse("20060102", fmt.Sprintf("%08d", curDate))
    if err != nil { return curDate }
    hset := map[int64]bool{}
    for _, h := range holidays {
        if h > 0 { hset[h] = true }
    }
    rem := daysToAdd
    for rem > 0 {
        t = t.AddDate(0, 0, 1)
        dInt, _ := strconv.ParseInt(t.Format("20060102"), 10, 64)
        if t.Weekday() != time.Sunday && t.Weekday() != time.Saturday && !hset[dInt] {
            rem--
        }
    }
    v, _ := strconv.ParseInt(t.Format("20060102"), 10, 64)
    return v
}
func cobolSetSubstr(dst interface{}, start, length int64, val string) {
    if sp, ok := dst.(*string); ok {
        st := int(start) - 1
        if st < 0 { st = 0 }
        end := st + int(length)
        if length <= 0 { end = st + len(val) }
        b := []byte(*sp)
        for len(b) < end { b = append(b, ' ') }
        for i := 0; i < end-st; i++ {
            if i < len(val) { b[st+i] = val[i] } else { b[st+i] = ' ' }
        }
        *sp = string(b)
        return
    }
    var leaves []reflect.Value
    collectLeafVals(reflect.ValueOf(dst), &leaves)
    if len(leaves) == 0 || !leaves[0].CanSet() { return }
    if leaves[0].Kind() == reflect.String {
        s := leaves[0].String()
        cobolSetSubstr(&s, start, length, val)
        leaves[0].SetString(s)
    } else if leaves[0].Kind() == reflect.Int64 {
        v, _ := strconv.ParseInt(strings.TrimSpace(val), 10, 64)
        leaves[0].SetInt(v)
    }
}
func cobolFillCurrentDate(dstPtr interface{}, widths ...int) {
    s := time.Now().Format("2006010215040500") + "+0000"
    var leaves []reflect.Value
    collectLeafVals(reflect.ValueOf(dstPtr), &leaves)
    pos := 0
    for i := 0; i < len(leaves); i++ {
        w := 0
        if i < len(widths) && widths[i] > 0 { w = widths[i] }
        if w <= 0 {
            if len(leaves) == 1 { w = 8 } else if i == 0 { w = 4 } else { w = 2 }
        }
        if pos >= len(s) { break }
        end := pos + w
        if end > len(s) { end = len(s) }
        chunk := s[pos:end]
        pos = end
        if leaves[i].CanSet() && leaves[i].Kind() == reflect.Int64 {
            v, _ := strconv.ParseInt(strings.TrimSpace(chunk), 10, 64)
            leaves[i].SetInt(v)
        } else if leaves[i].CanSet() && leaves[i].Kind() == reflect.String {
            leaves[i].SetString(chunk)
        }
    }
}

func cobolIntOfDate(d int64) int64 {
    if d <= 0 { return 0 }
    y := d / 10000
    m := (d / 100) % 100
    day := d % 100
    if m < 1 || m > 12 || day < 1 || day > 31 { return 0 }
    if m <= 2 { y-- }
    era := y / 400
    if y < 0 && y%400 != 0 { era-- }
    yoe := y - era*400
    mp := m - 3
    if m <= 2 { mp = m + 9 }
    doy := (153*mp+2)/5 + day - 1
    doe := yoe*365 + yoe/4 - yoe/100 + doy
    return era*146097 + doe - 719468 + 134775
}
func cobolDateOfInt(n int64) int64 {
    if n <= 0 { return 0 }
    z := (n - 134775) + 719468
    era := z / 146097
    if z < 0 && z%146097 != 0 { era-- }
    doe := z - era*146097
    yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
    y := yoe + era*400
    doy := doe - (365*yoe + yoe/4 - yoe/100)
    mp := (5*doy + 2) / 153
    day := doy - (153*mp+2)/5 + 1
    m := mp + 3
    if mp >= 10 { m = mp - 9 }
    if m <= 2 { y++ }
    return y*10000 + m*100 + day
}

// --- Fixed-point big.Rat math ---
func cPow10(s int) *big.Int {
    p := big.NewInt(1)
    ten := big.NewInt(10)
    for i := 0; i < s; i++ { p.Mul(p, ten) }
    return p
}
func cRat(val int64, scale int) *big.Rat {
    if scale == 0 { return new(big.Rat).SetInt64(val) }
    if scale < 0 {
        return new(big.Rat).SetInt(new(big.Int).Mul(big.NewInt(val), cPow10(-scale)))
    }
    return new(big.Rat).SetFrac(big.NewInt(val), cPow10(scale))
}
func cRatLit(lit string) *big.Rat {
    r, ok := new(big.Rat).SetString(strings.TrimSpace(lit))
    if !ok { return new(big.Rat) }
    return r
}
func cRatAdd(a, b *big.Rat) *big.Rat { return new(big.Rat).Add(a, b) }
func cRatSub(a, b *big.Rat) *big.Rat { return new(big.Rat).Sub(a, b) }
func cRatMul(a, b *big.Rat) *big.Rat { return new(big.Rat).Mul(a, b) }
func cRatDiv(a, b *big.Rat) *big.Rat {
    if b.Sign() == 0 { return new(big.Rat) }
    return new(big.Rat).Quo(a, b)
}
func cRatNeg(a *big.Rat) *big.Rat { return new(big.Rat).Neg(a) }
func cToInt(r *big.Rat, targetScale int, rounded bool, maxAbs int64, sizeErr *bool) int64 {
    var scaled *big.Rat
    if targetScale >= 0 {
        scaled = new(big.Rat).Mul(r, new(big.Rat).SetInt(cPow10(targetScale)))
    } else {
        scaled = new(big.Rat).Quo(r, new(big.Rat).SetInt(cPow10(-targetScale)))
    }
    num := new(big.Int).Set(scaled.Num())
    den := new(big.Int).Set(scaled.Denom())
    q, rem := new(big.Int), new(big.Int)
    q.QuoRem(num, den, rem)
    if rounded && rem.Sign() != 0 {
        absRem := new(big.Int).Abs(rem)
        absRem.Mul(absRem, big.NewInt(2))
        if absRem.Cmp(den) >= 0 {
            if scaled.Sign() >= 0 { q.Add(q, big.NewInt(1)) } else { q.Sub(q, big.NewInt(1)) }
        }
    }
    if !q.IsInt64() {
        *sizeErr = true
        return 0
    }
    v := q.Int64()
    if maxAbs > 0 && (v > maxAbs || v < -maxAbs) {
        *sizeErr = true
        return 0
    }
    *sizeErr = false
    return v
}
func cRescale(val int64, fromScale, toScale int) int64 {
    if fromScale == toScale { return val }
    var dummy bool
    return cToInt(cRat(val, fromScale), toScale, false, 0, &dummy)
}
func cAssignRat(dst *int64, r *big.Rat, targetScale int, rounded bool, maxAbs int64, sizeErr *bool) {
    var err bool
    v := cToInt(r, targetScale, rounded, maxAbs, &err)
    if err {
        *sizeErr = true
        return
    }
    *dst = v
}
func cAssignInt(dst *int64, newVal int64, maxAbs int64, sizeErr *bool) {
    if maxAbs > 0 && (newVal > maxAbs || newVal < -maxAbs) {
        *sizeErr = true
        return
    }
    *sizeErr = false
    *dst = newVal
}

// --- Reflect-based Cross-Module Marshaler ---
func collectLeafVals(v reflect.Value, out *[]reflect.Value) {
    for v.Kind() == reflect.Ptr { if v.IsNil() { return }; v = v.Elem() }
    switch v.Kind() {
    case reflect.Struct:
        for i := 0; i < v.NumField(); i++ { collectLeafVals(v.Field(i), out) }
    case reflect.Array, reflect.Slice:
        for i := 0; i < v.Len(); i++ { collectLeafVals(v.Index(i), out) }
    default:
        *out = append(*out, v)
    }
}

func cobolGroupStr(v interface{}) string {
    if s, ok := v.(string); ok { return s }
    var leaves []reflect.Value
    collectLeafVals(reflect.ValueOf(v), &leaves)
    var sb strings.Builder
    for _, lv := range leaves {
        sb.WriteString(fmt.Sprint(lv.Interface()))
    }
    return sb.String()
}
func cobolCopyStruct(srcPtr, dstPtr interface{}) {
    var sLeaves, dLeaves []reflect.Value
    collectLeafVals(reflect.ValueOf(srcPtr), &sLeaves)
    collectLeafVals(reflect.ValueOf(dstPtr), &dLeaves)
    n := len(sLeaves)
    if len(dLeaves) < n { n = len(dLeaves) }
    for i := 0; i < n; i++ {
        sv, dv := sLeaves[i], dLeaves[i]
        if dv.CanSet() && sv.Type() == dv.Type() {
            dv.Set(sv)
        }
    }
}


// --- IMS DL/I Hierarchical DB Runtime (CBLTDLI) ---
type imsNode struct {
    segName  string
    key      string
    fields   []interface{}
    parent   *imsNode
    children []*imsNode
}
type imsPCBState struct {
    root         *imsNode
    cursor       *imsNode
    parentAnchor *imsNode
}
var imsDBMap = map[string]*imsPCBState{}
var imsTraceLog []string

func imsReset() {
    imsDBMap = map[string]*imsPCBState{}
    imsTraceLog = nil
}
func imsGetState(dbName string) *imsPCBState {
    st, ok := imsDBMap[dbName]
    if !ok {
        st = &imsPCBState{root: &imsNode{segName: "__ROOT__"}}
        imsDBMap[dbName] = st
    }
    return st
}
func imsNormKey(k string) string {
    s := strings.TrimSpace(k)
    if v, err := strconv.ParseInt(s, 10, 64); err == nil {
        return strconv.FormatInt(v, 10)
    }
    return s
}
func imsExtractFields(ptr interface{}) ([]interface{}, string) {
    var leaves []reflect.Value
    collectLeafVals(reflect.ValueOf(ptr), &leaves)
    vals := make([]interface{}, len(leaves))
    for i, lv := range leaves {
        vals[i] = lv.Interface()
    }
    k := ""
    if len(vals) > 0 { k = imsNormKey(fmt.Sprint(vals[0])) }
    return vals, k
}
func imsWriteFields(ptr interface{}, vals []interface{}) {
    var leaves []reflect.Value
    collectLeafVals(reflect.ValueOf(ptr), &leaves)
    for i := 0; i < len(leaves) && i < len(vals); i++ {
        if leaves[i].CanSet() {
            rv := reflect.ValueOf(vals[i])
            if rv.Type() == leaves[i].Type() {
                leaves[i].Set(rv)
            }
        }
    }
}
func imsParseSSA(raw string) (seg string, hasQual bool, qualVal string) {
    s := strings.TrimSpace(raw)
    if idx := strings.Index(s, "("); idx != -1 {
        seg = strings.TrimSpace(s[:idx])
        inner := s[idx+1:]
        if end := strings.Index(inner, ")"); end != -1 {
            inner = inner[:end]
        }
        if eq := strings.Index(inner, "="); eq != -1 {
            hasQual = true
            qualVal = imsNormKey(inner[eq+1:])
        }
        return
    }
    seg = strings.TrimSpace(strings.Split(s, " ")[0])
    return
}
func imsMatchNode(n *imsNode, seg string, hasQual bool, qualVal string) bool {
    if seg != "" && n.segName != seg { return false }
    if hasQual && n.key != qualVal { return false }
    return true
}
func imsFindChain(cur *imsNode, ssas []string) *imsNode {
    if len(ssas) == 0 { return cur }
    seg, hq, qv := imsParseSSA(ssas[0])
    for _, ch := range cur.children {
        if imsMatchNode(ch, seg, hq, qv) {
            if len(ssas) == 1 { return ch }
            if found := imsFindChain(ch, ssas[1:]); found != nil { return found }
        }
    }
    return nil
}
func imsPreOrder(n *imsNode, out *[]*imsNode) {
    for _, ch := range n.children {
        *out = append(*out, ch)
        imsPreOrder(ch, out)
    }
}
func imsIsDescendant(ancestor, node *imsNode) bool {
    for cur := node; cur != nil; cur = cur.parent {
        if cur == ancestor { return true }
    }
    return false
}
func imsDumpTree(dbName string) string {
    st := imsGetState(dbName)
    var sb strings.Builder
    var walk func(n *imsNode, depth int)
    walk = func(n *imsNode, depth int) {
        for _, ch := range n.children {
            sb.WriteString(fmt.Sprintln(fmt.Sprintf("%s[%s key=%s]", strings.Repeat("  ", depth), ch.segName, ch.key), ch.fields))
            walk(ch, depth+1)
        }
    }
    walk(st.root, 0)
    return sb.String()
}
func cobolDliDispatch(args ...interface{}) {
    if len(args) < 3 { return }
    var fnRaw string
    imsWriteFields(&fnRaw, []interface{}{})
    var fnLeaves []reflect.Value
    collectLeafVals(reflect.ValueOf(args[0]), &fnLeaves)
    op := ""
    if len(fnLeaves) > 0 { op = strings.TrimSpace(fmt.Sprint(fnLeaves[0].Interface())) }

    var pcbLeaves []reflect.Value
    collectLeafVals(reflect.ValueOf(args[1]), &pcbLeaves)
    if len(pcbLeaves) < 5 { return }
    dbName := strings.TrimSpace(fmt.Sprint(pcbLeaves[0].Interface()))
    if dbName == "" { dbName = "BANKDB" }
    st := imsGetState(dbName)

    setPcb := func(lvl, status, seg string) {
        if len(pcbLeaves) > 1 && pcbLeaves[1].CanSet() && pcbLeaves[1].Kind() == reflect.String { pcbLeaves[1].SetString(lvl) }
        if len(pcbLeaves) > 2 && pcbLeaves[2].CanSet() && pcbLeaves[2].Kind() == reflect.String { pcbLeaves[2].SetString(status) }
        if len(pcbLeaves) > 5 && pcbLeaves[5].CanSet() && pcbLeaves[5].Kind() == reflect.String { pcbLeaves[5].SetString(seg) }
    }
    var ssas []string
    for _, a := range args[3:] {
        if a == nil { continue }
        var sl []reflect.Value
        collectLeafVals(reflect.ValueOf(a), &sl)
        if len(sl) > 0 {
            sv := strings.TrimSpace(fmt.Sprint(sl[0].Interface()))
            if sv != "" { ssas = append(ssas, sv) }
        }
    }
    ioPtr := args[2]
    statusOut := "  "
    segOut := ""

    switch op {
    case "ISRT":
        if len(ssas) == 0 { statusOut = "AJ"; break }
        parent := st.root
        if len(ssas) > 1 {
            parent = imsFindChain(st.root, ssas[:len(ssas)-1])
            if parent == nil { statusOut = "GE"; break }
        }
        seg, _, _ := imsParseSSA(ssas[len(ssas)-1])
        vals, key := imsExtractFields(ioPtr)
        dup := false
        for _, ch := range parent.children {
            if ch.segName == seg && ch.key == key { dup = true; break }
        }
        if dup { statusOut = "II"; break }
        nd := &imsNode{segName: seg, key: key, fields: vals, parent: parent}
        parent.children = append(parent.children, nd)
        st.cursor = nd
        if len(ssas) == 1 { st.parentAnchor = nd }
        segOut = seg
        setPcb(fmt.Sprintf("%02d", len(ssas)), "  ", segOut)

    case "GU", "GHU":
        nd := imsFindChain(st.root, ssas)
        if nd == nil {
            st.cursor = nil
            statusOut = "GE"
            setPcb("00", "GE", "")
        } else {
            st.cursor = nd
            st.parentAnchor = nd
            imsWriteFields(ioPtr, nd.fields)
            segOut = nd.segName
            setPcb(fmt.Sprintf("%02d", len(ssas)), "  ", segOut)
        }

    case "GNP", "GHNP":
        if st.parentAnchor == nil { statusOut = "GP"; setPcb("00", "GP", ""); break }
        var list []*imsNode
        imsPreOrder(st.parentAnchor, &list)
        startIdx := 0
        if st.cursor != nil && st.cursor != st.parentAnchor && imsIsDescendant(st.parentAnchor, st.cursor) {
            for i, x := range list {
                if x == st.cursor { startIdx = i + 1; break }
            }
        }
        var seg string; var hq bool; var qv string
        if len(ssas) > 0 { seg, hq, qv = imsParseSSA(ssas[len(ssas)-1]) }
        var found *imsNode
        for i := startIdx; i < len(list); i++ {
            if imsMatchNode(list[i], seg, hq, qv) { found = list[i]; break }
        }
        if found == nil {
            statusOut = "GE"
            setPcb("00", "GE", "")
        } else {
            st.cursor = found // NAO sobrescreve parentAnchor!
            imsWriteFields(ioPtr, found.fields)
            segOut = found.segName
            setPcb("02", "  ", segOut)
        }

    case "GN", "GHN":
        var list []*imsNode
        imsPreOrder(st.root, &list)
        startIdx := 0
        if st.cursor != nil {
            for i, x := range list {
                if x == st.cursor { startIdx = i + 1; break }
            }
        }
        var seg string; var hq bool; var qv string
        if len(ssas) > 0 { seg, hq, qv = imsParseSSA(ssas[len(ssas)-1]) }
        var found *imsNode
        for i := startIdx; i < len(list); i++ {
            if imsMatchNode(list[i], seg, hq, qv) { found = list[i]; break }
        }
        if found == nil {
            statusOut = "GB"
            setPcb("00", "GB", "")
        } else {
            st.cursor = found
            st.parentAnchor = found
            imsWriteFields(ioPtr, found.fields)
            segOut = found.segName
            setPcb("01", "  ", segOut)
        }

    case "REPL":
        if st.cursor == nil { statusOut = "DJ"; setPcb("00", "DJ", ""); break }
        vals, _ := imsExtractFields(ioPtr)
        st.cursor.fields = vals
        segOut = st.cursor.segName
        setPcb("02", "  ", segOut)

    case "DLET":
        if st.cursor == nil || st.cursor.parent == nil { statusOut = "DJ"; setPcb("00", "DJ", ""); break }
        par := st.cursor.parent
        for i, ch := range par.children {
            if ch == st.cursor {
                par.children = append(par.children[:i], par.children[i+1:]...)
                break
            }
        }
        segOut = st.cursor.segName
        st.cursor = nil
        setPcb("02", "  ", segOut)
    }
    imsTraceLog = append(imsTraceLog, fmt.Sprintf("[TRACE DLI] op=%-4s ssa=%v -> status=%q seg=%s", op, ssas, statusOut, segOut))
}
func cobolExecDli(op, dbName string, ioPtr interface{}, dibstatPtr *string, ssas ...string) {
    upOp := strings.ToUpper(strings.TrimSpace(op))
    if upOp == "CHKP" || upOp == "SYNC" || upOp == "XRST" {
        if dibstatPtr != nil { *dibstatPtr = "  " }
        return
    }
    if dbName == "" { dbName = "BANKDB" }
    pcb := struct{ Db, Lvl, St, Proc, Seg string }{Db: dbName}
    fn := upOp
    if fn == "GHU" { fn = "GU" }
    if fn == "GHN" { fn = "GN" }
    if fn == "GHNP" { fn = "GNP" }
    args := []interface{}{&fn, &pcb, ioPtr}
    for i := range ssas {
        s := ssas[i]
        args = append(args, &s)
    }
    cobolDliDispatch(args...)
    if dibstatPtr != nil { *dibstatPtr = pcb.St }
}
func init() { cobolRegister("CBLTDLI", cobolDliDispatch) }

func cobolAbend(code int, msg string) {
    exitCode := code
    if exitCode <= 0 || exitCode > 125 {
        exitCode = 1
    }
    fmt.Fprintln(os.Stderr, fmt.Sprintf("[COBOL ABEND %d] %s", code, msg))
    os.Exit(exitCode)
}
func cobolCall(mod string, args ...interface{}) {
    up := strings.ToUpper(mod)
    if up == "CEE3ABD" || up == "ILBOABN0" {
        code := 1
        for _, a := range args {
            if p, ok := a.(*int64); ok && p != nil && *p > 0 {
                code = int(*p)
                break
            }
        }
        cobolAbend(code, up + " called")
    }
    fn, ok := cobolRegistry[up]
    if !ok { return }
    fn(args...)
}

// --- In-Memory ISAM Store for FILEIO0 ---
type cobolIsamTable struct {
    rows   map[string]string
    keys   []string
    cursor int
}
var cobolIsamDB = map[string]*cobolIsamTable{}

var cobolWsResets []func()
func cobolRegisterReset(fn func()) { cobolWsResets = append(cobolWsResets, fn) }
func cobolIsamReset() { cobolIsamDB = map[string]*cobolIsamTable{}; for _, fn := range cobolWsResets { fn() } }
func getTable(name string) *cobolIsamTable {
    t, ok := cobolIsamDB[name]
    if !ok {
        t = &cobolIsamTable{rows: map[string]string{}, cursor: -1}
        cobolIsamDB[name] = t
    }
    return t
}
func rebuildKeys(t *cobolIsamTable) {
    t.keys = t.keys[:0]
    for k := range t.rows { t.keys = append(t.keys, k) }
    sort.Strings(t.keys)
}

// --- Generic COBOL File I/O + Zoned Decimal Overpunch Codec ---
func cobolParseZoned(s string) int64 {
    t := strings.TrimSpace(s)
    if t == "" { return 0 }
    sign := int64(1)
    b := []byte(t)
    last := b[len(b)-1]
    switch {
    case last == '{':
        b[len(b)-1] = '0'
    case last >= 'A' && last <= 'I':
        b[len(b)-1] = '1' + (last - 'A')
    case last == '}':
        b[len(b)-1] = '0'; sign = -1
    case last >= 'J' && last <= 'R':
        b[len(b)-1] = '1' + (last - 'J'); sign = -1
    }
    v, err := strconv.ParseInt(string(b), 10, 64)
    if err != nil { return 0 }
    return v * sign
}
func cobolFormatZoned(val int64, width int, signed bool) string {
    if width <= 0 { return fmt.Sprint(val) }
    neg := val < 0
    av := val
    if av < 0 { av = -av }
    s := fmt.Sprintf("%0*d", width, av)
    if len(s) > width { s = s[len(s)-width:] }
    if signed && len(s) > 0 {
        b := []byte(s)
        d := b[len(b)-1] - '0'
        if neg {
            if d == 0 { b[len(b)-1] = '}' } else { b[len(b)-1] = 'J' + (d - 1) }
        } else {
            if d == 0 { b[len(b)-1] = '{' } else { b[len(b)-1] = 'A' + (d - 1) }
        }
        return string(b)
    }
    return s
}
func cobolParseBinary(b []byte, signed bool) int64 {
    if len(b) == 0 { return 0 }
    var u uint64
    for _, by := range b { u = (u << 8) | uint64(by) }
    if signed && (b[0]&0x80) != 0 {
        switch len(b) {
        case 2:
            return int64(int16(uint16(u)))
        case 4:
            return int64(int32(uint32(u)))
        default:
            return int64(u)
        }
    }
    return int64(u)
}
func cobolFormatBinary(val int64, w int) []byte {
    if w <= 0 { return nil }
    out := make([]byte, w)
    u := uint64(val)
    for i := w - 1; i >= 0; i-- {
        out[i] = byte(u & 0xFF)
        u >>= 8
    }
    return out
}
func cobolParsePacked(b []byte) int64 {
    if len(b) == 0 { return 0 }
    var v int64
    for i := 0; i < len(b)-1; i++ {
        v = v*10 + int64((b[i]>>4)&0x0F)
        v = v*10 + int64(b[i]&0x0F)
    }
    last := b[len(b)-1]
    v = v*10 + int64((last>>4)&0x0F)
    if (last & 0x0F) == 0x0D { v = -v }
    return v
}
func cobolFormatPacked(val int64, w int, signed bool) []byte {
    if w <= 0 { return nil }
    neg := val < 0
    av := val
    if av < 0 { av = -av }
    out := make([]byte, w)
    var nib byte = 0x0F
    if signed {
        if neg { nib = 0x0D } else { nib = 0x0C }
    }
    out[w-1] = byte((av%10)<<4) | nib
    av /= 10
    for i := w - 2; i >= 0; i-- {
        lo := byte(av % 10); av /= 10
        hi := byte(av % 10); av /= 10
        out[i] = (hi << 4) | lo
    }
    return out
}
func cobolUnpackFixedEx(line string, dstPtr interface{}, widths []int, signed []bool, usages []string) {
    var leaves []reflect.Value
    collectLeafVals(reflect.ValueOf(dstPtr), &leaves)
    pos := 0
    for i := 0; i < len(leaves) && i < len(widths); i++ {
        w := widths[i]
        if w <= 0 { continue }
        usg := "D"
        if i < len(usages) && usages[i] != "" { usg = usages[i] }
        sig := false
        if i < len(signed) { sig = signed[i] }
        chunk := ""
        if pos < len(line) {
            end := pos + w
            if end > len(line) {
                padCh := " "
                if usg != "D" { padCh = string([]byte{0}) }
                chunk = line[pos:] + strings.Repeat(padCh, end-len(line))
            } else {
                chunk = line[pos:end]
            }
        } else {
            if usg != "D" { chunk = strings.Repeat(string([]byte{0}), w) } else { chunk = strings.Repeat(" ", w) }
        }
        pos += w
        if !leaves[i].CanSet() { continue }
        if leaves[i].Kind() == reflect.Int64 {
            if usg == "B" {
                leaves[i].SetInt(cobolParseBinary([]byte(chunk), sig))
            } else if usg == "P" {
                leaves[i].SetInt(cobolParsePacked([]byte(chunk)))
            } else {
                leaves[i].SetInt(cobolParseZoned(chunk))
            }
        } else if leaves[i].Kind() == reflect.String {
            leaves[i].SetString(chunk)
        }
    }
}
func cobolPackFixedEx(srcPtr interface{}, widths []int, signed []bool, usages []string) string {
    var leaves []reflect.Value
    collectLeafVals(reflect.ValueOf(srcPtr), &leaves)
    var sb strings.Builder
    for i := 0; i < len(leaves) && i < len(widths); i++ {
        w := widths[i]
        if w <= 0 { continue }
        sig := false
        if i < len(signed) { sig = signed[i] }
        usg := "D"
        if i < len(usages) && usages[i] != "" { usg = usages[i] }
        if leaves[i].Kind() == reflect.Int64 {
            if usg == "B" {
                sb.Write(cobolFormatBinary(leaves[i].Int(), w))
            } else if usg == "P" {
                sb.Write(cobolFormatPacked(leaves[i].Int(), w, sig))
            } else {
                sb.WriteString(cobolFormatZoned(leaves[i].Int(), w, sig))
            }
        } else if leaves[i].Kind() == reflect.String {
            s := leaves[i].String()
            if len(s) >= w { sb.WriteString(s[:w]) } else { sb.WriteString(s + strings.Repeat(" ", w-len(s))) }
        }
    }
    return sb.String()
}
func cobolUnpackFixed(line string, dstPtr interface{}, widths []int, signed []bool) {
    cobolUnpackFixedEx(line, dstPtr, widths, signed, nil)
}
func cobolPackFixed(srcPtr interface{}, widths []int, signed []bool) string {
    return cobolPackFixedEx(srcPtr, widths, signed, nil)
}
func cobolSetFileStatus(stPtr interface{}, code string) {
    if stPtr == nil { return }
    var leaves []reflect.Value
    collectLeafVals(reflect.ValueOf(stPtr), &leaves)
    if len(leaves) == 1 && leaves[0].CanSet() && leaves[0].Kind() == reflect.String {
        leaves[0].SetString(code)
    } else if len(leaves) >= 2 {
        if leaves[0].CanSet() && leaves[0].Kind() == reflect.String && len(code) >= 1 { leaves[0].SetString(code[0:1]) }
        if leaves[1].CanSet() && leaves[1].Kind() == reflect.String && len(code) >= 2 { leaves[1].SetString(code[1:2]) }
    }
}

type cobolGenFile struct {
    dd        string
    isIndexed bool
    isRandom  bool
    mode      string
    pkOff     int
    pkLen     int
    akOff     int
    akLen     int
    rows      []string
    usages    []string
    pkOrder   []int
    pkMap     map[string]int
    akMap     map[string][]int
    cursor    int
    lastIdx   int
    outFile   *os.File
}
var cobolGenFiles = map[string]*cobolGenFile{}

func cobolGenSetUsages(fileName string, usages []string) {
    if gf, ok := cobolGenFiles[fileName]; ok {
        gf.usages = usages
    }
}

func cobolSliceKey(line string, off, length int) string {
    if length <= 0 || off+length > len(line) { return "" }
    return line[off : off+length]
}
func cobolResolveOutPath(gf *cobolGenFile) string {
    outPath := os.Getenv("COBOL_OUT_" + strings.ToUpper(gf.dd))
    if outPath == "" && (gf.mode == "OUTPUT" || gf.mode == "EXTEND") {
        outPath = os.Getenv("COBOL_DD_" + strings.ToUpper(gf.dd))
    }
    return outPath
}
func cobolFlushGenFile(gf *cobolGenFile) {
    if gf.mode != "OUTPUT" && gf.mode != "I-O" && gf.mode != "EXTEND" {
        return
    }
    outPath := cobolResolveOutPath(gf)
    if outPath == "" {
        return
    }
    if len(gf.rows) == 0 {
        _ = os.WriteFile(outPath, []byte{}, 0644)
        return
    }
    _ = os.WriteFile(outPath, []byte(strings.Join(gf.rows, string([]byte{10}))+string([]byte{10})), 0644)
}
func cobolRebuildGenIdx(gf *cobolGenFile) {
    gf.pkMap = map[string]int{}
    gf.akMap = map[string][]int{}
    gf.pkOrder = gf.pkOrder[:0]
    for i, r := range gf.rows {
        gf.pkOrder = append(gf.pkOrder, i)
        if gf.pkLen > 0 {
            pk := cobolSliceKey(r, gf.pkOff, gf.pkLen)
            gf.pkMap[pk] = i
        }
        if gf.akLen > 0 {
            ak := cobolSliceKey(r, gf.akOff, gf.akLen)
            gf.akMap[ak] = append(gf.akMap[ak], i)
        }
    }
    if gf.isIndexed && gf.pkLen > 0 {
        sort.SliceStable(gf.pkOrder, func(a, b int) bool {
            ka := cobolSliceKey(gf.rows[gf.pkOrder[a]], gf.pkOff, gf.pkLen)
            kb := cobolSliceKey(gf.rows[gf.pkOrder[b]], gf.pkOff, gf.pkLen)
            return ka < kb
        })
    }
}
func cobolGenOpen(fileName, dd, mode string, isIndexed, isRandom bool, pkOff, pkLen, akOff, akLen int, statusPtr interface{}) {
    gf := &cobolGenFile{
        dd: dd, isIndexed: isIndexed, isRandom: isRandom, mode: mode,
        pkOff: pkOff, pkLen: pkLen, akOff: akOff, akLen: akLen,
        pkMap: map[string]int{}, akMap: map[string][]int{}, lastIdx: -1,
    }
    path := os.Getenv("COBOL_DD_" + strings.ToUpper(dd))
    if mode == "INPUT" || mode == "I-O" {
        if path == "" {
            cobolSetFileStatus(statusPtr, "35")
            cobolGenFiles[fileName] = gf
            return
        }
        if raw, err := os.ReadFile(path); err == nil {
            for _, ln := range strings.Split(strings.ReplaceAll(string(raw), string([]byte{13, 10}), string([]byte{10})), string([]byte{10})) {
                if ln != "" { gf.rows = append(gf.rows, ln) }
            }
            cobolRebuildGenIdx(gf)
        } else {
            cobolSetFileStatus(statusPtr, "35")
            cobolGenFiles[fileName] = gf
            return
        }
    } else if mode == "EXTEND" {
        if path != "" {
            if raw, err := os.ReadFile(path); err == nil {
                for _, ln := range strings.Split(strings.ReplaceAll(string(raw), string([]byte{13, 10}), string([]byte{10})), string([]byte{10})) {
                    if ln != "" { gf.rows = append(gf.rows, ln) }
                }
                cobolRebuildGenIdx(gf)
            }
        }
        if outPath := cobolResolveOutPath(gf); outPath != "" && !gf.isIndexed {
            if f, err := os.OpenFile(outPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644); err == nil {
                gf.outFile = f
            }
        } else {
            cobolFlushGenFile(gf)
        }
    } else if mode == "OUTPUT" {
        if outPath := cobolResolveOutPath(gf); outPath != "" && !gf.isIndexed {
            if f, err := os.Create(outPath); err == nil {
                gf.outFile = f
            }
        } else {
            cobolFlushGenFile(gf)
        }
    }
    cobolGenFiles[fileName] = gf
    cobolSetFileStatus(statusPtr, "00")
}
func cobolGenClose(fileName string, statusPtr interface{}) {
    gf, ok := cobolGenFiles[fileName]
    if !ok { cobolSetFileStatus(statusPtr, "00"); return }
    if gf.outFile != nil {
        _ = gf.outFile.Close()
        gf.outFile = nil
    } else {
        cobolFlushGenFile(gf)
    }
    cobolSetFileStatus(statusPtr, "00")
}
func cobolGenRead(fileName string, dstPtr interface{}, widths []int, signed []bool, keyPtr interface{}, kWidths []int, kSigned []bool, useAlt bool, statusPtr interface{}, ioErr *bool) {
    gf, ok := cobolGenFiles[fileName]
    if !ok { cobolSetFileStatus(statusPtr, "47"); *ioErr = true; return }
    *ioErr = false
    if gf.isIndexed && (gf.isRandom || useAlt) && keyPtr != nil {
        kStr := cobolPackFixed(keyPtr, kWidths, kSigned)
        idx := -1
        if useAlt {
            if lst := gf.akMap[kStr]; len(lst) > 0 { idx = lst[0] }
        } else {
            if i, exists := gf.pkMap[kStr]; exists { idx = i }
        }
        if idx < 0 || idx >= len(gf.rows) {
            cobolSetFileStatus(statusPtr, "23"); *ioErr = true; return
        }
        gf.lastIdx = idx
        for pos, rIdx := range gf.pkOrder {
            if rIdx == idx {
                gf.cursor = pos + 1
                break
            }
        }
        cobolUnpackFixedEx(gf.rows[idx], dstPtr, widths, signed, gf.usages)
        cobolSetFileStatus(statusPtr, "00")
        return
    }
    if gf.cursor >= len(gf.rows) {
        cobolSetFileStatus(statusPtr, "10"); *ioErr = true; return
    }
    physIdx := gf.cursor
    if gf.isIndexed && gf.pkLen > 0 && len(gf.pkOrder) == len(gf.rows) {
        physIdx = gf.pkOrder[gf.cursor]
    }
    gf.lastIdx = physIdx
    cobolUnpackFixedEx(gf.rows[physIdx], dstPtr, widths, signed, gf.usages)
    gf.cursor++
    cobolSetFileStatus(statusPtr, "00")
}
func cobolGenWrite(fileName string, srcPtr interface{}, widths []int, signed []bool, isRewrite bool, statusPtr interface{}, ioErr *bool) {
    gf, ok := cobolGenFiles[fileName]
    if !ok { cobolSetFileStatus(statusPtr, "48"); *ioErr = true; return }
    *ioErr = false
    rec := cobolPackFixedEx(srcPtr, widths, signed, gf.usages)
    if gf.isIndexed && gf.pkLen > 0 {
        pk := cobolSliceKey(rec, gf.pkOff, gf.pkLen)
        if isRewrite {
            if idx, exists := gf.pkMap[pk]; exists {
                gf.rows[idx] = rec
                cobolRebuildGenIdx(gf)
                cobolFlushGenFile(gf)
                cobolSetFileStatus(statusPtr, "00")
                return
            }
            cobolSetFileStatus(statusPtr, "23"); *ioErr = true; return
        }
        if _, exists := gf.pkMap[pk]; exists {
            cobolSetFileStatus(statusPtr, "22"); *ioErr = true; return
        }
        gf.rows = append(gf.rows, rec)
        cobolRebuildGenIdx(gf)
        cobolFlushGenFile(gf)
        cobolSetFileStatus(statusPtr, "00")
        return
    }
    gf.rows = append(gf.rows, rec)
    if gf.outFile != nil {
        _, _ = gf.outFile.WriteString(rec + string([]byte{10}))
    } else {
        cobolFlushGenFile(gf)
    }
    cobolSetFileStatus(statusPtr, "00")
}

func cobolIsamOp(op, table, key string, data *string, status *string, ioErr *bool, keyOut ...*string) {
    t := getTable(table)
    *ioErr = false
    switch op {
    case "OPEN":
        *status = "00"
    case "CLOSE":
        *status = "00"
    case "WRITE":
        if _, exists := t.rows[key]; exists {
            *status = "22"; *ioErr = true; return
        }
        t.rows[key] = *data
        *status = "00"
    case "REWRITE":
        if _, exists := t.rows[key]; !exists {
            *status = "23"; *ioErr = true; return
        }
        t.rows[key] = *data
        *status = "00"
    case "DELETE":
        if _, exists := t.rows[key]; !exists {
            *status = "23"; *ioErr = true; return
        }
        delete(t.rows, key)
        *status = "00"
    case "READ":
        val, exists := t.rows[key]
        if !exists {
            *status = "23"; *ioErr = true; return
        }
        *data = val
        *status = "00"
    case "START":
        rebuildKeys(t)
        t.cursor = -1
        for i, k := range t.keys {
            if k >= key {
                t.cursor = i
                *status = "00"
                return
            }
        }
        *status = "23"; *ioErr = true
    case "READ_NEXT":
        if t.cursor < 0 || t.cursor >= len(t.keys) {
            *status = "10"; *ioErr = true; return
        }
        k := t.keys[t.cursor]
        t.cursor++
        *data = t.rows[k]
        *status = "00"
        if len(keyOut) > 0 && keyOut[0] != nil { *keyOut[0] = k }
    }
}

type WorkingStorage struct {
    FdTranfileRec FdTranfileRec
    FdCardxrefRec FdCardxrefRec
    FdTrantypeRec FdTrantypeRec
    FdTranCatRecord FdTranCatRecord
    FdReptfileRec string
    FdDateparmRec string
    TranRecord TranRecord
    TranfileStatus TranfileStatus
    CardXrefRecord CardXrefRecord
    CardxrefStatus CardxrefStatus
    TranTypeRecord TranTypeRecord
    TrantypeStatus TrantypeStatus
    TranCatRecord TranCatRecord
    TrancatgStatus TrancatgStatus
    ReportNameHeader ReportNameHeader
    TransactionDetailReport TransactionDetailReport
    TransactionHeader1 TransactionHeader1
    TransactionHeader2 string
    ReportPageTotals ReportPageTotals
    ReportAccountTotals ReportAccountTotals
    ReportGrandTotals ReportGrandTotals
    TranreptStatus TranreptStatus
    DateparmStatus DateparmStatus
    WsDateparmRecord WsDateparmRecord
    WsReportVars WsReportVars
    IoStatus IoStatus
    TwoBytesBinary int64
    TwoBytesAlpha TwoBytesAlpha
    IoStatus04 IoStatus04
    ApplResult int64
    EndOfFile string
    Abcode int64
    Timing int64
}

type FdTranfileRec struct {
    FdTransData string
    FdTranProcTs string
    FdFiller string
}

type FdCardxrefRec struct {
    FdXrefCardNum string
    FdXrefData string
}

type FdTrantypeRec struct {
    FdTranType string
    FdTranData string
}

type FdTranCatRecord_FdTranCatKey struct {
    FdTranTypeCd string
    FdTranCatCd int64
}

type FdTranCatRecord struct {
    FdTranCatKey FdTranCatRecord_FdTranCatKey
    FdTranCatData string
}

type TranRecord struct {
    TranId string
    TranTypeCd string
    TranCatCd int64
    TranSource string
    TranDesc string
    TranAmt int64
    TranMerchantId int64
    TranMerchantName string
    TranMerchantCity string
    TranMerchantZip string
    TranCardNum string
    TranOrigTs string
    TranProcTs string
    Filler1 string
}

type TranfileStatus struct {
    TranfileStat1 string
    TranfileStat2 string
}

type CardXrefRecord struct {
    XrefCardNum string
    XrefCustId int64
    XrefAcctId int64
    Filler2 string
}

type CardxrefStatus struct {
    CardxrefStat1 string
    CardxrefStat2 string
}

type TranTypeRecord struct {
    TranType string
    TranTypeDesc string
    Filler3 string
}

type TrantypeStatus struct {
    TrantypeStat1 string
    TrantypeStat2 string
}

type TranCatRecord_TranCatKey struct {
    TranTypeCd string
    TranCatCd int64
}

type TranCatRecord struct {
    TranCatKey TranCatRecord_TranCatKey
    TranCatTypeDesc string
    Filler4 string
}

type TrancatgStatus struct {
    TrancatgStat1 string
    TrancatgStat2 string
}

type ReportNameHeader struct {
    ReptShortName string
    ReptLongName string
    ReptDateHeader string
    ReptStartDate string
    Filler5 string
    ReptEndDate string
}

type TransactionDetailReport struct {
    TranReportTransId string
    Filler6 string
    TranReportAccountId string
    Filler7 string
    TranReportTypeCd string
    Filler8 string
    TranReportTypeDesc string
    Filler9 string
    TranReportCatCd int64
    Filler10 string
    TranReportCatDesc string
    Filler11 string
    TranReportSource string
    Filler12 string
    TranReportAmt string
    Filler13 string
}

type TransactionHeader1 struct {
    Filler14 string
    Filler15 string
    Filler16 string
    Filler17 string
    Filler18 string
    Filler19 string
    Filler20 string
}

type ReportPageTotals struct {
    Filler21 string
    Filler22 string
    ReptPageTotal string
}

type ReportAccountTotals struct {
    Filler23 string
    Filler24 string
    ReptAccountTotal string
}

type ReportGrandTotals struct {
    Filler25 string
    Filler26 string
    ReptGrandTotal string
}

type TranreptStatus struct {
    ReptfileStat1 string
    ReptfileStat2 string
}

type DateparmStatus struct {
    DateparmStat1 string
    DateparmStat2 string
}

type WsDateparmRecord struct {
    WsStartDate string
    Filler27 string
    WsEndDate string
}

type WsReportVars struct {
    WsFirstTime string
    WsLineCounter int64
    WsPageSize int64
    WsBlankLine string
    WsPageTotal int64
    WsAccountTotal int64
    WsGrandTotal int64
    WsCurrCardNum string
}

type IoStatus struct {
    IoStat1 string
    IoStat2 string
}

type TwoBytesAlpha struct {
    TwoBytesLeft string
    TwoBytesRight string
}

type IoStatus04 struct {
    IoStatus0401 int64
    IoStatus0403 int64
}


func Executar_Cbtrn03c() {
    var ws WorkingStorage
    ws.ReportNameHeader.ReptShortName = "DALYREPT"
    ws.ReportNameHeader.ReptLongName = "Daily Transaction Report"
    ws.ReportNameHeader.ReptDateHeader = "Date Range: "
    ws.ReportNameHeader.ReptStartDate = ""
    ws.ReportNameHeader.Filler5 = " to "
    ws.ReportNameHeader.ReptEndDate = ""
    ws.TransactionDetailReport.Filler6 = ""
    ws.TransactionDetailReport.Filler7 = ""
    ws.TransactionDetailReport.Filler8 = "-"
    ws.TransactionDetailReport.Filler9 = ""
    ws.TransactionDetailReport.Filler10 = "-"
    ws.TransactionDetailReport.Filler11 = ""
    ws.TransactionDetailReport.Filler12 = ""
    ws.TransactionDetailReport.Filler13 = ""
    ws.TransactionHeader1.Filler14 = "Transaction ID"
    ws.TransactionHeader1.Filler15 = "Account ID"
    ws.TransactionHeader1.Filler16 = "Transaction Type"
    ws.TransactionHeader1.Filler17 = "Tran Category"
    ws.TransactionHeader1.Filler18 = "Tran Source"
    ws.TransactionHeader1.Filler19 = ""
    ws.TransactionHeader1.Filler20 = "        Amount"
    ws.TransactionHeader2 = strings.Repeat("-", 133)
    ws.ReportPageTotals.Filler21 = "Page Total"
    ws.ReportPageTotals.Filler22 = strings.Repeat(".", 86)
    ws.ReportAccountTotals.Filler23 = "Account Total"
    ws.ReportAccountTotals.Filler24 = strings.Repeat(".", 84)
    ws.ReportGrandTotals.Filler25 = "Grand Total"
    ws.ReportGrandTotals.Filler26 = strings.Repeat(".", 86)
    ws.WsReportVars.WsFirstTime = "Y"
    ws.WsReportVars.WsLineCounter = 0
    ws.WsReportVars.WsPageSize = 20
    ws.WsReportVars.WsBlankLine = ""
    ws.WsReportVars.WsPageTotal = 0
    ws.WsReportVars.WsAccountTotal = 0
    ws.WsReportVars.WsGrandTotal = 0
    ws.WsReportVars.WsCurrCardNum = ""
    ws.IoStatus04.IoStatus0401 = 0
    ws.IoStatus04.IoStatus0403 = 0
    ws.EndOfFile = "N"
    _ = ws
    var returnCode int64; _ = returnCode

    goback := false; _ = goback
    cobolSizeErr := false; _ = cobolSizeErr
    cobolIoErr := false; _ = cobolIoErr
    var para_f0550DateparmRead, para_f1000TranfileGetNext, para_f1100WriteTransactionReport, para_f1110WritePageTotals, para_f1120WriteAccountTotals, para_f1110WriteGrandTotals, para_f1120WriteHeaders, para_f1111WriteReportRec, para_f1120WriteDetail, para_f0000TranfileOpen, para_f0100ReptfileOpen, para_f0200CardxrefOpen, para_f0300TrantypeOpen, para_f0400TrancatgOpen, para_f0500DateparmOpen, para_f1500ALookupXref, para_f1500BLookupTrantype, para_f1500CLookupTrancatg, para_f9000TranfileClose, para_f9100ReptfileClose, para_f9200CardxrefClose, para_f9300TrantypeClose, para_f9400TrancatgClose, para_f9500DateparmClose, para_f9999AbendProgram, para_f9910DisplayIoStatus func()
    _ = para_f0550DateparmRead
    _ = para_f1000TranfileGetNext
    _ = para_f1100WriteTransactionReport
    _ = para_f1110WritePageTotals
    _ = para_f1120WriteAccountTotals
    _ = para_f1110WriteGrandTotals
    _ = para_f1120WriteHeaders
    _ = para_f1111WriteReportRec
    _ = para_f1120WriteDetail
    _ = para_f0000TranfileOpen
    _ = para_f0100ReptfileOpen
    _ = para_f0200CardxrefOpen
    _ = para_f0300TrantypeOpen
    _ = para_f0400TrancatgOpen
    _ = para_f0500DateparmOpen
    _ = para_f1500ALookupXref
    _ = para_f1500BLookupTrantype
    _ = para_f1500CLookupTrancatg
    _ = para_f9000TranfileClose
    _ = para_f9100ReptfileClose
    _ = para_f9200CardxrefClose
    _ = para_f9300TrantypeClose
    _ = para_f9400TrancatgClose
    _ = para_f9500DateparmClose
    _ = para_f9999AbendProgram
    _ = para_f9910DisplayIoStatus
    cobolParas := make([]func() int, 26)
    var cobolRunRange func(startPC, stopAfterPC int)
    cobolRunRange = func(startPC, stopAfterPC int) {
        for pc := startPC; pc >= 0 && pc < len(cobolParas) && !goback; {
            next := cobolParas[pc]()
            if goback { return }
            if next >= 0 { pc = next; continue }
            if pc == stopAfterPC { return }
            pc++
        }
    }
    _ = cobolRunRange
    cobolParas[0] = func() int {
        cobolGenRead("DATE-PARMS-FILE", &ws.WsDateparmRecord, []int{10, 1, 10}, []bool{false, false, false}, nil, nil, nil, false, &ws.DateparmStatus, &cobolIoErr)
        switch cobolGroupStr(ws.DateparmStatus) {
        case "00":
            ws.ApplResult = 0
        case "10":
            ws.ApplResult = 16
        default:
            ws.ApplResult = 12
        }
        if ((ws.ApplResult == 0)) {
            fmt.Println("Reporting from ", ws.WsDateparmRecord.WsStartDate, " to ", ws.WsDateparmRecord.WsEndDate)
        } else {
            if ((ws.ApplResult == 16)) {
                ws.EndOfFile = "Y"
            } else {
                fmt.Println("ERROR READING DATEPARM FILE")
                cobolCopyStruct(&ws.DateparmStatus, &ws.IoStatus)
                para_f9910DisplayIoStatus()
                if goback { return -1 }
                para_f9999AbendProgram()
                if goback { return -1 }
            }
        }
        return -1
    }
    para_f0550DateparmRead = func() { cobolRunRange(0, 0) }
    cobolParas[1] = func() int {
        cobolGenRead("TRANSACT-FILE", &ws.TranRecord, []int{16, 2, 4, 10, 100, 11, 9, 50, 50, 10, 16, 26, 26, 20}, []bool{false, false, false, false, false, true, false, false, false, false, false, false, false, false}, nil, nil, nil, false, &ws.TranfileStatus, &cobolIoErr)
        switch cobolGroupStr(ws.TranfileStatus) {
        case "00":
            ws.ApplResult = 0
        case "10":
            ws.ApplResult = 16
        default:
            ws.ApplResult = 12
        }
        if ((ws.ApplResult == 0)) {
        } else {
            if ((ws.ApplResult == 16)) {
                ws.EndOfFile = "Y"
            } else {
                fmt.Println("ERROR READING TRANSACTION FILE")
                cobolCopyStruct(&ws.TranfileStatus, &ws.IoStatus)
                para_f9910DisplayIoStatus()
                if goback { return -1 }
                para_f9999AbendProgram()
                if goback { return -1 }
            }
        }
        return -1
    }
    para_f1000TranfileGetNext = func() { cobolRunRange(1, 1) }
    cobolParas[2] = func() int {
        if strings.TrimRight(ws.WsReportVars.WsFirstTime, " ") == strings.TrimRight("Y", " ") {
            ws.WsReportVars.WsFirstTime = "N"
            ws.ReportNameHeader.ReptStartDate = ws.WsDateparmRecord.WsStartDate
            ws.ReportNameHeader.ReptEndDate = ws.WsDateparmRecord.WsEndDate
            para_f1120WriteHeaders()
            if goback { return -1 }
        }
        if cobolMod(ws.WsReportVars.WsLineCounter, ws.WsReportVars.WsPageSize) == 0 {
            para_f1110WritePageTotals()
            if goback { return -1 }
            para_f1120WriteHeaders()
            if goback { return -1 }
        }
        ws.WsReportVars.WsPageTotal = cToInt(cRatAdd(cRat(ws.WsReportVars.WsPageTotal, 2), cRat(ws.TranRecord.TranAmt, 2)), 2, false, 99999999999, &cobolSizeErr)
        ws.WsReportVars.WsAccountTotal = cToInt(cRatAdd(cRat(ws.WsReportVars.WsAccountTotal, 2), cRat(ws.TranRecord.TranAmt, 2)), 2, false, 99999999999, &cobolSizeErr)
        para_f1120WriteDetail()
        if goback { return -1 }
        return -1
    }
    para_f1100WriteTransactionReport = func() { cobolRunRange(2, 2) }
    cobolParas[3] = func() int {
        ws.ReportPageTotals.ReptPageTotal = formatCobolEdited(ws.WsReportVars.WsPageTotal, true)
        ws.FdReptfileRec = cobolPackFixed(&ws.ReportPageTotals, []int{11, 86, 16}, []bool{false, false, false})
        para_f1111WriteReportRec()
        if goback { return -1 }
        ws.WsReportVars.WsGrandTotal = cToInt(cRatAdd(cRat(ws.WsReportVars.WsGrandTotal, 2), cRat(ws.WsReportVars.WsPageTotal, 2)), 2, false, 99999999999, &cobolSizeErr)
        ws.WsReportVars.WsPageTotal = 0
        ws.WsReportVars.WsLineCounter = cToInt(cRatAdd(cRat(ws.WsReportVars.WsLineCounter, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        ws.FdReptfileRec = ws.TransactionHeader2
        para_f1111WriteReportRec()
        if goback { return -1 }
        ws.WsReportVars.WsLineCounter = cToInt(cRatAdd(cRat(ws.WsReportVars.WsLineCounter, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        return -1
    }
    para_f1110WritePageTotals = func() { cobolRunRange(3, 3) }
    cobolParas[4] = func() int {
        ws.ReportAccountTotals.ReptAccountTotal = formatCobolEdited(ws.WsReportVars.WsAccountTotal, true)
        ws.FdReptfileRec = cobolPackFixed(&ws.ReportAccountTotals, []int{13, 84, 16}, []bool{false, false, false})
        para_f1111WriteReportRec()
        if goback { return -1 }
        ws.WsReportVars.WsAccountTotal = 0
        ws.WsReportVars.WsLineCounter = cToInt(cRatAdd(cRat(ws.WsReportVars.WsLineCounter, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        ws.FdReptfileRec = ws.TransactionHeader2
        para_f1111WriteReportRec()
        if goback { return -1 }
        ws.WsReportVars.WsLineCounter = cToInt(cRatAdd(cRat(ws.WsReportVars.WsLineCounter, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        return -1
    }
    para_f1120WriteAccountTotals = func() { cobolRunRange(4, 4) }
    cobolParas[5] = func() int {
        ws.ReportGrandTotals.ReptGrandTotal = formatCobolEdited(ws.WsReportVars.WsGrandTotal, true)
        ws.FdReptfileRec = cobolPackFixed(&ws.ReportGrandTotals, []int{11, 86, 16}, []bool{false, false, false})
        para_f1111WriteReportRec()
        if goback { return -1 }
        return -1
    }
    para_f1110WriteGrandTotals = func() { cobolRunRange(5, 5) }
    cobolParas[6] = func() int {
        ws.FdReptfileRec = cobolPackFixed(&ws.ReportNameHeader, []int{38, 41, 12, 10, 4, 10}, []bool{false, false, false, false, false, false})
        para_f1111WriteReportRec()
        if goback { return -1 }
        ws.WsReportVars.WsLineCounter = cToInt(cRatAdd(cRat(ws.WsReportVars.WsLineCounter, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        ws.FdReptfileRec = ws.WsReportVars.WsBlankLine
        para_f1111WriteReportRec()
        if goback { return -1 }
        ws.WsReportVars.WsLineCounter = cToInt(cRatAdd(cRat(ws.WsReportVars.WsLineCounter, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        ws.FdReptfileRec = cobolPackFixed(&ws.TransactionHeader1, []int{17, 12, 19, 35, 14, 1, 16}, []bool{false, false, false, false, false, false, false})
        para_f1111WriteReportRec()
        if goback { return -1 }
        ws.WsReportVars.WsLineCounter = cToInt(cRatAdd(cRat(ws.WsReportVars.WsLineCounter, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        ws.FdReptfileRec = ws.TransactionHeader2
        para_f1111WriteReportRec()
        if goback { return -1 }
        ws.WsReportVars.WsLineCounter = cToInt(cRatAdd(cRat(ws.WsReportVars.WsLineCounter, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        return -1
    }
    para_f1120WriteHeaders = func() { cobolRunRange(6, 6) }
    cobolParas[7] = func() int {
        cobolGenWrite("REPORT-FILE", &ws.FdReptfileRec, []int{133}, []bool{false}, false, &ws.TranreptStatus, &cobolIoErr)
        if strings.TrimRight(cobolGroupStr(ws.TranreptStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = 0
        } else {
            ws.ApplResult = 12
        }
        if ((ws.ApplResult == 0)) {
        } else {
            fmt.Println("ERROR WRITING REPTFILE")
            cobolCopyStruct(&ws.TranreptStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return -1 }
            para_f9999AbendProgram()
            if goback { return -1 }
        }
        return -1
    }
    para_f1111WriteReportRec = func() { cobolRunRange(7, 7) }
    cobolParas[8] = func() int {
        ws.TransactionDetailReport = TransactionDetailReport{}
        ws.TransactionDetailReport.Filler8 = "-"
        ws.TransactionDetailReport.Filler10 = "-"
        ws.TransactionDetailReport.TranReportTransId = ws.TranRecord.TranId
        ws.TransactionDetailReport.TranReportAccountId = fmt.Sprintf("%011d", ws.CardXrefRecord.XrefAcctId)
        ws.TransactionDetailReport.TranReportTypeCd = ws.TranRecord.TranTypeCd
        ws.TransactionDetailReport.TranReportTypeDesc = ws.TranTypeRecord.TranTypeDesc
        ws.TransactionDetailReport.TranReportCatCd = ws.TranRecord.TranCatCd
        ws.TransactionDetailReport.TranReportCatDesc = ws.TranCatRecord.TranCatTypeDesc
        ws.TransactionDetailReport.TranReportSource = ws.TranRecord.TranSource
        ws.TransactionDetailReport.TranReportAmt = formatCobolEdited(ws.TranRecord.TranAmt, false)
        ws.FdReptfileRec = cobolPackFixed(&ws.TransactionDetailReport, []int{16, 1, 11, 1, 2, 1, 15, 1, 4, 1, 29, 1, 10, 4, 15, 2}, []bool{false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false})
        para_f1111WriteReportRec()
        if goback { return -1 }
        ws.WsReportVars.WsLineCounter = cToInt(cRatAdd(cRat(ws.WsReportVars.WsLineCounter, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        return -1
    }
    para_f1120WriteDetail = func() { cobolRunRange(8, 8) }
    cobolParas[9] = func() int {
        ws.ApplResult = 8
        cobolGenOpen("TRANSACT-FILE", "TRANFILE", "INPUT", false, false, 0, 0, 0, 0, &ws.TranfileStatus)
        if strings.TrimRight(cobolGroupStr(ws.TranfileStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = 0
        } else {
            ws.ApplResult = 12
        }
        if ((ws.ApplResult == 0)) {
        } else {
            fmt.Println("ERROR OPENING TRANFILE")
            cobolCopyStruct(&ws.TranfileStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return -1 }
            para_f9999AbendProgram()
            if goback { return -1 }
        }
        return -1
    }
    para_f0000TranfileOpen = func() { cobolRunRange(9, 9) }
    cobolParas[10] = func() int {
        ws.ApplResult = 8
        cobolGenOpen("REPORT-FILE", "TRANREPT", "OUTPUT", false, false, 0, 0, 0, 0, &ws.TranreptStatus)
        if strings.TrimRight(cobolGroupStr(ws.TranreptStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = 0
        } else {
            ws.ApplResult = 12
        }
        if ((ws.ApplResult == 0)) {
        } else {
            fmt.Println("ERROR OPENING REPTFILE")
            cobolCopyStruct(&ws.TranreptStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return -1 }
            para_f9999AbendProgram()
            if goback { return -1 }
        }
        return -1
    }
    para_f0100ReptfileOpen = func() { cobolRunRange(10, 10) }
    cobolParas[11] = func() int {
        ws.ApplResult = 8
        cobolGenOpen("XREF-FILE", "CARDXREF", "INPUT", true, true, 0, 16, 0, 0, &ws.CardxrefStatus)
        if strings.TrimRight(cobolGroupStr(ws.CardxrefStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = 0
        } else {
            ws.ApplResult = 12
        }
        if ((ws.ApplResult == 0)) {
        } else {
            fmt.Println("ERROR OPENING CROSS REF FILE")
            cobolCopyStruct(&ws.CardxrefStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return -1 }
            para_f9999AbendProgram()
            if goback { return -1 }
        }
        return -1
    }
    para_f0200CardxrefOpen = func() { cobolRunRange(11, 11) }
    cobolParas[12] = func() int {
        ws.ApplResult = 8
        cobolGenOpen("TRANTYPE-FILE", "TRANTYPE", "INPUT", true, true, 0, 2, 0, 0, &ws.TrantypeStatus)
        if strings.TrimRight(cobolGroupStr(ws.TrantypeStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = 0
        } else {
            ws.ApplResult = 12
        }
        if ((ws.ApplResult == 0)) {
        } else {
            fmt.Println("ERROR OPENING TRANSACTION TYPE FILE")
            cobolCopyStruct(&ws.TrantypeStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return -1 }
            para_f9999AbendProgram()
            if goback { return -1 }
        }
        return -1
    }
    para_f0300TrantypeOpen = func() { cobolRunRange(12, 12) }
    cobolParas[13] = func() int {
        ws.ApplResult = 8
        cobolGenOpen("TRANCATG-FILE", "TRANCATG", "INPUT", true, true, 0, 6, 0, 0, &ws.TrancatgStatus)
        if strings.TrimRight(cobolGroupStr(ws.TrancatgStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = 0
        } else {
            ws.ApplResult = 12
        }
        if ((ws.ApplResult == 0)) {
        } else {
            fmt.Println("ERROR OPENING TRANSACTION CATG FILE")
            cobolCopyStruct(&ws.TrancatgStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return -1 }
            para_f9999AbendProgram()
            if goback { return -1 }
        }
        return -1
    }
    para_f0400TrancatgOpen = func() { cobolRunRange(13, 13) }
    cobolParas[14] = func() int {
        ws.ApplResult = 8
        cobolGenOpen("DATE-PARMS-FILE", "DATEPARM", "INPUT", false, false, 0, 0, 0, 0, &ws.DateparmStatus)
        if strings.TrimRight(cobolGroupStr(ws.DateparmStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = 0
        } else {
            ws.ApplResult = 12
        }
        if ((ws.ApplResult == 0)) {
        } else {
            fmt.Println("ERROR OPENING DATE PARM FILE")
            cobolCopyStruct(&ws.DateparmStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return -1 }
            para_f9999AbendProgram()
            if goback { return -1 }
        }
        return -1
    }
    para_f0500DateparmOpen = func() { cobolRunRange(14, 14) }
    cobolParas[15] = func() int {
        cobolGenRead("XREF-FILE", &ws.CardXrefRecord, []int{16, 9, 11, 14}, []bool{false, false, false, false}, &ws.FdCardxrefRec.FdXrefCardNum, []int{16}, []bool{false}, false, &ws.CardxrefStatus, &cobolIoErr)
        if cobolIoErr {
            fmt.Println("INVALID CARD NUMBER : ", ws.FdCardxrefRec.FdXrefCardNum)
            cobolUnpackFixed(fmt.Sprintf("%02d", 23), &ws.IoStatus, []int{1, 1}, []bool{false, false})
            para_f9910DisplayIoStatus()
            if goback { return -1 }
            para_f9999AbendProgram()
            if goback { return -1 }
        }
        return -1
    }
    para_f1500ALookupXref = func() { cobolRunRange(15, 15) }
    cobolParas[16] = func() int {
        cobolGenRead("TRANTYPE-FILE", &ws.TranTypeRecord, []int{2, 50, 8}, []bool{false, false, false}, &ws.FdTrantypeRec.FdTranType, []int{2}, []bool{false}, false, &ws.TrantypeStatus, &cobolIoErr)
        if cobolIoErr {
            fmt.Println("INVALID TRANSACTION TYPE : ", ws.FdTrantypeRec.FdTranType)
            cobolUnpackFixed(fmt.Sprintf("%02d", 23), &ws.IoStatus, []int{1, 1}, []bool{false, false})
            para_f9910DisplayIoStatus()
            if goback { return -1 }
            para_f9999AbendProgram()
            if goback { return -1 }
        }
        return -1
    }
    para_f1500BLookupTrantype = func() { cobolRunRange(16, 16) }
    cobolParas[17] = func() int {
        cobolGenRead("TRANCATG-FILE", &ws.TranCatRecord, []int{2, 4, 50, 4}, []bool{false, false, false, false}, &ws.FdTranCatRecord.FdTranCatKey, []int{2, 4}, []bool{false, false}, false, &ws.TrancatgStatus, &cobolIoErr)
        if cobolIoErr {
            fmt.Println("INVALID TRAN CATG KEY : ", cobolPackFixed(&ws.FdTranCatRecord.FdTranCatKey, []int{2, 4}, []bool{false, false}))
            cobolUnpackFixed(fmt.Sprintf("%02d", 23), &ws.IoStatus, []int{1, 1}, []bool{false, false})
            para_f9910DisplayIoStatus()
            if goback { return -1 }
            para_f9999AbendProgram()
            if goback { return -1 }
        }
        return -1
    }
    para_f1500CLookupTrancatg = func() { cobolRunRange(17, 17) }
    cobolParas[18] = func() int {
        cAssignInt(&ws.ApplResult, cToInt(cRatAdd(cRatLit("8"), cRatLit("0")), 0, false, 999999999, &cobolSizeErr), 999999999, &cobolSizeErr)
        cobolGenClose("TRANSACT-FILE", &ws.TranfileStatus)
        if strings.TrimRight(cobolGroupStr(ws.TranfileStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = cToInt(cRatSub(cRat(ws.ApplResult, 0), cRat(ws.ApplResult, 0)), 0, false, 999999999, &cobolSizeErr)
        } else {
            cAssignInt(&ws.ApplResult, cToInt(cRatAdd(cRatLit("12"), cRatLit("0")), 0, false, 999999999, &cobolSizeErr), 999999999, &cobolSizeErr)
        }
        if ((ws.ApplResult == 0)) {
        } else {
            fmt.Println("ERROR CLOSING POSTED TRANSACTION FILE")
            cobolCopyStruct(&ws.TranfileStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return -1 }
            para_f9999AbendProgram()
            if goback { return -1 }
        }
        return -1
    }
    para_f9000TranfileClose = func() { cobolRunRange(18, 18) }
    cobolParas[19] = func() int {
        cAssignInt(&ws.ApplResult, cToInt(cRatAdd(cRatLit("8"), cRatLit("0")), 0, false, 999999999, &cobolSizeErr), 999999999, &cobolSizeErr)
        cobolGenClose("REPORT-FILE", &ws.TranreptStatus)
        if strings.TrimRight(cobolGroupStr(ws.TranreptStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = cToInt(cRatSub(cRat(ws.ApplResult, 0), cRat(ws.ApplResult, 0)), 0, false, 999999999, &cobolSizeErr)
        } else {
            cAssignInt(&ws.ApplResult, cToInt(cRatAdd(cRatLit("12"), cRatLit("0")), 0, false, 999999999, &cobolSizeErr), 999999999, &cobolSizeErr)
        }
        if ((ws.ApplResult == 0)) {
        } else {
            fmt.Println("ERROR CLOSING REPORT FILE")
            cobolCopyStruct(&ws.TranreptStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return -1 }
            para_f9999AbendProgram()
            if goback { return -1 }
        }
        return -1
    }
    para_f9100ReptfileClose = func() { cobolRunRange(19, 19) }
    cobolParas[20] = func() int {
        ws.ApplResult = 8
        cobolGenClose("XREF-FILE", &ws.CardxrefStatus)
        if strings.TrimRight(cobolGroupStr(ws.CardxrefStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = 0
        } else {
            ws.ApplResult = 12
        }
        if ((ws.ApplResult == 0)) {
        } else {
            fmt.Println("ERROR CLOSING CROSS REF FILE")
            cobolCopyStruct(&ws.CardxrefStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return -1 }
            para_f9999AbendProgram()
            if goback { return -1 }
        }
        return -1
    }
    para_f9200CardxrefClose = func() { cobolRunRange(20, 20) }
    cobolParas[21] = func() int {
        ws.ApplResult = 8
        cobolGenClose("TRANTYPE-FILE", &ws.TrantypeStatus)
        if strings.TrimRight(cobolGroupStr(ws.TrantypeStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = 0
        } else {
            ws.ApplResult = 12
        }
        if ((ws.ApplResult == 0)) {
        } else {
            fmt.Println("ERROR CLOSING TRANSACTION TYPE FILE")
            cobolCopyStruct(&ws.TrantypeStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return -1 }
            para_f9999AbendProgram()
            if goback { return -1 }
        }
        return -1
    }
    para_f9300TrantypeClose = func() { cobolRunRange(21, 21) }
    cobolParas[22] = func() int {
        ws.ApplResult = 8
        cobolGenClose("TRANCATG-FILE", &ws.TrancatgStatus)
        if strings.TrimRight(cobolGroupStr(ws.TrancatgStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = 0
        } else {
            ws.ApplResult = 12
        }
        if ((ws.ApplResult == 0)) {
        } else {
            fmt.Println("ERROR CLOSING TRANSACTION CATG FILE")
            cobolCopyStruct(&ws.TrancatgStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return -1 }
            para_f9999AbendProgram()
            if goback { return -1 }
        }
        return -1
    }
    para_f9400TrancatgClose = func() { cobolRunRange(22, 22) }
    cobolParas[23] = func() int {
        ws.ApplResult = 8
        cobolGenClose("DATE-PARMS-FILE", &ws.DateparmStatus)
        if strings.TrimRight(cobolGroupStr(ws.DateparmStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = 0
        } else {
            ws.ApplResult = 12
        }
        if ((ws.ApplResult == 0)) {
        } else {
            fmt.Println("ERROR CLOSING DATE PARM FILE")
            cobolCopyStruct(&ws.DateparmStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return -1 }
            para_f9999AbendProgram()
            if goback { return -1 }
        }
        return -1
    }
    para_f9500DateparmClose = func() { cobolRunRange(23, 23) }
    cobolParas[24] = func() int {
        fmt.Println("ABENDING PROGRAM")
        ws.Timing = 0
        ws.Abcode = 999
        cobolCall("CEE3ABD", nil, &ws.Timing)
        return -1
    }
    para_f9999AbendProgram = func() { cobolRunRange(24, 24) }
    cobolParas[25] = func() int {
        if !cobolIsNumeric(ws.IoStatus) || strings.TrimRight(ws.IoStatus.IoStat1, " ") == strings.TrimRight("9", " ") {
            cobolSetSubstr(&ws.IoStatus04, 1, 1, fmt.Sprint(ws.IoStatus.IoStat1))
            ws.TwoBytesBinary = 0
            ws.TwoBytesAlpha.TwoBytesRight = ws.IoStatus.IoStat2
            ws.IoStatus04.IoStatus0403 = ws.TwoBytesBinary
            fmt.Println("FILE STATUS IS: NNNN", cobolPackFixed(&ws.IoStatus04, []int{1, 3}, []bool{false, false}))
        } else {
            cobolUnpackFixed("0000", &ws.IoStatus04, []int{1, 3}, []bool{false, false})
            cobolSetSubstr(&ws.IoStatus04, 3, 2, cobolPackFixed(&ws.IoStatus, []int{1, 1}, []bool{false, false}))
            fmt.Println("FILE STATUS IS: NNNN", cobolPackFixed(&ws.IoStatus04, []int{1, 3}, []bool{false, false}))
        }
        return -1
    }
    para_f9910DisplayIoStatus = func() { cobolRunRange(25, 25) }
    fmt.Println("START OF EXECUTION OF PROGRAM CBTRN03C")
    para_f0000TranfileOpen()
    if goback { return }
    para_f0100ReptfileOpen()
    if goback { return }
    para_f0200CardxrefOpen()
    if goback { return }
    para_f0300TrantypeOpen()
    if goback { return }
    para_f0400TrancatgOpen()
    if goback { return }
    para_f0500DateparmOpen()
    if goback { return }
    para_f0550DateparmRead()
    if goback { return }
    for !(strings.TrimRight(ws.EndOfFile, " ") == strings.TrimRight("Y", " ")) {
        if strings.TrimRight(ws.EndOfFile, " ") == strings.TrimRight("N", " ") {
            para_f1000TranfileGetNext()
            if goback { return }
            if cobolSubstr(ws.TranRecord.TranProcTs, 1, 10) >= ws.WsDateparmRecord.WsStartDate && cobolSubstr(ws.TranRecord.TranProcTs, 1, 10) <= ws.WsDateparmRecord.WsEndDate {
            } else {
            }
            if strings.TrimRight(ws.EndOfFile, " ") == strings.TrimRight("N", " ") {
                fmt.Println(cobolPackFixed(&ws.TranRecord, []int{16, 2, 4, 10, 100, 11, 9, 50, 50, 10, 16, 26, 26, 20}, []bool{false, false, false, false, false, true, false, false, false, false, false, false, false, false}))
                if strings.TrimRight(ws.WsReportVars.WsCurrCardNum, " ") != strings.TrimRight(ws.TranRecord.TranCardNum, " ") {
                    if strings.TrimRight(ws.WsReportVars.WsFirstTime, " ") == strings.TrimRight("N", " ") {
                        para_f1120WriteAccountTotals()
                        if goback { return }
                    }
                    ws.WsReportVars.WsCurrCardNum = ws.TranRecord.TranCardNum
                    ws.FdCardxrefRec.FdXrefCardNum = ws.TranRecord.TranCardNum
                    para_f1500ALookupXref()
                    if goback { return }
                }
                ws.FdTrantypeRec.FdTranType = ws.TranRecord.TranTypeCd
                para_f1500BLookupTrantype()
                if goback { return }
                ws.FdTranCatRecord.FdTranCatKey.FdTranTypeCd = ws.TranRecord.TranTypeCd
                ws.FdTranCatRecord.FdTranCatKey.FdTranCatCd = ws.TranRecord.TranCatCd
                para_f1500CLookupTrancatg()
                if goback { return }
                para_f1100WriteTransactionReport()
                if goback { return }
            } else {
                fmt.Println("TRAN-AMT ", ws.TranRecord.TranAmt)
                fmt.Println("WS-PAGE-TOTAL", ws.WsReportVars.WsPageTotal)
                ws.WsReportVars.WsPageTotal = cToInt(cRatAdd(cRat(ws.WsReportVars.WsPageTotal, 2), cRat(ws.TranRecord.TranAmt, 2)), 2, false, 99999999999, &cobolSizeErr)
                para_f1110WritePageTotals()
                if goback { return }
                para_f1110WriteGrandTotals()
                if goback { return }
            }
        }
    }
    para_f9000TranfileClose()
    if goback { return }
    para_f9100ReptfileClose()
    if goback { return }
    para_f9200CardxrefClose()
    if goback { return }
    para_f9300TrantypeClose()
    if goback { return }
    para_f9400TrancatgClose()
    if goback { return }
    para_f9500DateparmClose()
    if goback { return }
    fmt.Println("END OF EXECUTION OF PROGRAM CBTRN03C")
    goback = true; return
}

func main() {

    Executar_Cbtrn03c()
    fmt.Println("[CERTIFICADO GO] CBTRN03C OK")
}

func formatCobolEdited(val int64, isSignedPlus bool) string {
	neg := val < 0
	absVal := val
	if neg {
		absVal = -absVal
	}
	if absVal == 0 {
		return strings.Repeat(" ", 15)
	}
	dollars := absVal / 100
	cents := absVal % 100

	formattedDollars := ""
	if dollars > 0 {
		dStr := strconv.FormatInt(dollars, 10)
		var parts []string
		for i := len(dStr); i > 0; i -= 3 {
			start := i - 3
			if start < 0 { start = 0 }
			parts = append([]string{dStr[start:i]}, parts...)
		}
		formattedDollars = strings.Join(parts, ",")
	}
	numStr := fmt.Sprintf("%s.%02d", formattedDollars, cents)

	sign := " "
	if isSignedPlus {
		if neg { sign = "-" } else { sign = "+" }
	} else {
		if neg { sign = "-" }
	}

	if len(numStr) > 14 {
		numStr = numStr[len(numStr)-14:]
	}
	padded := strings.Repeat(" ", 14-len(numStr)) + numStr
	return sign + padded
}
