package mapper

// MappingTable 物资编码映射表
type MappingTable struct {
	hisToGTIN map[string]string // HIS编码 -> GTIN
	gtinToHIS map[string]string // GTIN -> HIS编码
	items     []MappingItem     // 原始映射条目
}

// MappingItem 映射条目
type MappingItem struct {
	HisCode     string // HIS物资编码
	Gtin        string // GS1 GTIN
	Description string // 物资描述
	Unit        string // 单位
}

// NewMappingTable 创建空的映射表
func NewMappingTable() *MappingTable {
	return &MappingTable{
		hisToGTIN: make(map[string]string),
		gtinToHIS: make(map[string]string),
		items:     []MappingItem{},
	}
}

// HisCodeToGTIN 通过 HIS 编码查找 GTIN
func (m *MappingTable) HisCodeToGTIN(hisCode string) (string, bool) {
	gtin, ok := m.hisToGTIN[hisCode]
	return gtin, ok
}

// GTINToHisCode 通过 GTIN 查找 HIS 编码
func (m *MappingTable) GTINToHisCode(gtin string) (string, bool) {
	his, ok := m.gtinToHIS[gtin]
	return his, ok
}

// AddMapping 添加一条映射
func (m *MappingTable) AddMapping(item MappingItem) {
	m.items = append(m.items, item)
	m.hisToGTIN[item.HisCode] = item.Gtin
	m.gtinToHIS[item.Gtin] = item.HisCode
}

// Size 返回映射表大小
func (m *MappingTable) Size() int {
	return len(m.items)
}

// GetAllItems 返回所有映射条目
func (m *MappingTable) GetAllItems() []MappingItem {
	return m.items
}
