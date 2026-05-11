package matcher

import (
	"gs1-code-offline-resolver/internal/loader"
	"gs1-code-offline-resolver/internal/mapper"
	"sync"
)

// MatchStatus 匹配状态
type MatchStatus string

const (
	StatusMatched          MatchStatus = "matched"           // 匹配
	StatusMissing          MatchStatus = "missing"           // 缺少记录
	StatusBatchMismatch    MatchStatus = "batch_mismatch"    // 批次不匹配
	StatusQtyMismatch      MatchStatus = "qty_mismatch"      // 数量差异
	StatusLocationMismatch MatchStatus = "location_mismatch" // 位置差异
)

// MatchResult 匹配结果
type MatchResult struct {
	ScanRecord       *loader.ScanRecord
	MatchedInventory *loader.InventoryItem
	ExpectedQty      int
	ActualQty        int
	Delta            int
	Status           MatchStatus
}

// Matcher 匹配引擎
type Matcher struct {
	deltaThreshold int // 差异阈值
}

// ParsedScan 解析后的扫码记录
type ParsedScan struct {
	Code     string
	Location string
	GTIN     string
	Batch    string
}

// NewMatcher 创建匹配引擎
func NewMatcher() *Matcher {
	return &Matcher{
		deltaThreshold: 0,
	}
}

// NewMatcherWithThreshold 创建带阈值的匹配引擎
func NewMatcherWithThreshold(threshold int) *Matcher {
	return &Matcher{
		deltaThreshold: threshold,
	}
}

// Match 执行扫码记录与库存的匹配
func (m *Matcher) Match(scanRecords []loader.ScanRecord, inventory []loader.InventoryItem, mapping *mapper.MappingTable) []MatchResult {
	results := []MatchResult{}

	// 构建库存索引: GTIN+BatchNumber+Location -> InventoryItem
	inventoryIndex := buildInventoryIndex(inventory)

	// 遍历扫码记录
	for _, scan := range scanRecords {
		result := MatchResult{
			ScanRecord: &scan,
			Status:     StatusMissing,
		}

		// 获取 GTIN (可能需要通过映射表转换)
		gtin := scan.Code
		if mapping != nil {
			if mapped, ok := mapping.HisCodeToGTIN(scan.Code); ok {
				gtin = mapped
			}
		}

		// 查找匹配的库存记录
		key := buildKey(gtin, "", scan.Location)
		if inv, ok := inventoryIndex[key]; ok {
			result.MatchedInventory = inv
			result.ExpectedQty = inv.Quantity
			result.ActualQty = inv.Quantity // 扫码记录不包含数量，只有库存有
			result.Delta = 0
			result.Status = StatusMatched
		} else {
			// 尝试只按 GTIN 查找
			for _, inv := range inventory {
				if inv.GTIN == gtin {
					result.MatchedInventory = &inv
					result.ExpectedQty = inv.Quantity
					result.ActualQty = inv.Quantity
					result.Status = StatusMatched
					break
				}
			}
		}

		results = append(results, result)
	}

	// 检查库存中有多余记录的情况
	for _, inv := range inventory {
		found := false
		for _, result := range results {
			if result.MatchedInventory != nil && result.MatchedInventory.GTIN == inv.GTIN &&
				result.MatchedInventory.BatchNumber == inv.BatchNumber {
				found = true
				break
			}
		}
		// 如果库存中有但扫码记录中没有，说明缺失
		if !found {
			results = append(results, MatchResult{
				MatchedInventory: &inv,
				ExpectedQty:      0,
				ActualQty:        inv.Quantity,
				Delta:            inv.Quantity,
				Status:           StatusMissing,
			})
		}
	}

	return results
}

// MatchWithParsed 使用解析后的 GTIN 进行匹配
func (m *Matcher) MatchWithParsed(parsedScans []ParsedScan, inventory []loader.InventoryItem, mapping *mapper.MappingTable) []MatchResult {
	results := []MatchResult{}

	// 构建库存索引: GTIN+BatchNumber+Location -> InventoryItem
	inventoryIndex := buildInventoryIndexWithBatch(inventory)

	// 遍历解析后的扫码记录
	for _, scan := range parsedScans {
		result := MatchResult{
			Status: StatusMissing,
		}

		// 优先使用解析后的 GTIN
		gtin := scan.GTIN
		if mapping != nil && gtin == "" {
			if mapped, ok := mapping.HisCodeToGTIN(scan.Code); ok {
				gtin = mapped
			}
		}

		// 查找匹配的库存记录 (GTIN + Batch + Location)
		key := buildKey(gtin, scan.Batch, scan.Location)
		if inv, ok := inventoryIndex[key]; ok {
			result.MatchedInventory = inv
			result.ExpectedQty = inv.Quantity
			result.ActualQty = inv.Quantity
			result.Delta = 0
			result.Status = StatusMatched
		} else {
			// 尝试只按 GTIN + Batch 查找（忽略位置）
			for _, inv := range inventory {
				if inv.GTIN == gtin && inv.BatchNumber == scan.Batch {
					result.MatchedInventory = &inv
					result.ExpectedQty = inv.Quantity
					result.ActualQty = inv.Quantity
					result.Status = StatusMatched
					break
				}
			}
		}

		results = append(results, result)
	}

	// 检查库存中有多余记录的情况
	for _, inv := range inventory {
		found := false
		for _, result := range results {
			if result.MatchedInventory != nil && result.MatchedInventory.GTIN == inv.GTIN &&
				result.MatchedInventory.BatchNumber == inv.BatchNumber {
				found = true
				break
			}
		}
		// 如果库存中有但扫码记录中没有，说明缺失
		if !found {
			results = append(results, MatchResult{
				MatchedInventory: &inv,
				ExpectedQty:      0,
				ActualQty:        inv.Quantity,
				Delta:            inv.Quantity,
				Status:           StatusMissing,
			})
		}
	}

	return results
}

// MatchWithBatch 考虑批次的匹配
func (m *Matcher) MatchWithBatch(scanRecords []loader.ScanRecord, inventory []loader.InventoryItem, mapping *mapper.MappingTable) []MatchResult {
	results := []MatchResult{}

	// 构建库存索引
	inventoryIndex := buildInventoryIndexWithBatch(inventory)

	// 遍历扫码记录
	for _, scan := range scanRecords {
		result := MatchResult{
			ScanRecord: &scan,
			Status:     StatusMissing,
		}

		gtin := scan.Code
		if mapping != nil {
			if mapped, ok := mapping.HisCodeToGTIN(scan.Code); ok {
				gtin = mapped
			}
		}

		// 查找完全匹配 (GTIN + BatchNumber + Location)
		key := buildKey(gtin, "", scan.Location)
		if inv, ok := inventoryIndex[key]; ok {
			result.MatchedInventory = inv
			result.ExpectedQty = inv.Quantity
			result.ActualQty = inv.Quantity
			result.Delta = 0
			result.Status = StatusMatched
		}

		results = append(results, result)
	}

	return results
}

// buildInventoryIndex 构建库存索引 (按 GTIN+Location)
func buildInventoryIndex(inventory []loader.InventoryItem) map[string]*loader.InventoryItem {
	index := make(map[string]*loader.InventoryItem)
	for i := range inventory {
		inv := &inventory[i]
		key := buildKey(inv.GTIN, "", inv.Location)
		index[key] = inv
	}
	return index
}

// buildInventoryIndexWithBatch 构建库存索引 (按 GTIN+BatchNumber+Location)
func buildInventoryIndexWithBatch(inventory []loader.InventoryItem) map[string]*loader.InventoryItem {
	index := make(map[string]*loader.InventoryItem)
	for i := range inventory {
		inv := &inventory[i]
		key := buildKey(inv.GTIN, inv.BatchNumber, inv.Location)
		index[key] = inv
	}
	return index
}

// buildKey 构建索引键
func buildKey(gtin, batch, location string) string {
	return gtin + "|" + batch + "|" + location
}

// MatchWithParsedParallel 使用并行处理解析后的扫码记录
func (m *Matcher) MatchWithParsedParallel(parsedScans []ParsedScan, inventory []loader.InventoryItem, mapping *mapper.MappingTable, workers int) []MatchResult {
	if workers <= 0 {
		workers = 4
	}

	// 构建库存索引
	inventoryIndex := buildInventoryIndexWithBatch(inventory)

	// 创建结果通道
	resultChan := make(chan MatchResult, len(parsedScans))
	// 创建工作池
	wg := sync.WaitGroup{}

	// 分配任务
	tasks := make(chan ParsedScan, len(parsedScans))
	for _, scan := range parsedScans {
		tasks <- scan
	}
	close(tasks)

	// 启动 workers
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for scan := range tasks {
				result := m.matchOneScanParallel(scan, inventory, inventoryIndex, mapping)
				resultChan <- result
			}
		}()
	}

	// 等待完成
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// 收集结果
	var results []MatchResult
	for result := range resultChan {
		results = append(results, result)
	}

	// 检查库存中有多余记录的情况
	inventoryUsed := make(map[string]bool)
	for _, result := range results {
		if result.MatchedInventory != nil {
			key := result.MatchedInventory.GTIN + "|" + result.MatchedInventory.BatchNumber
			inventoryUsed[key] = true
		}
	}

	for _, inv := range inventory {
		key := inv.GTIN + "|" + inv.BatchNumber
		if !inventoryUsed[key] {
			results = append(results, MatchResult{
				MatchedInventory: &inv,
				ExpectedQty:      0,
				ActualQty:        inv.Quantity,
				Delta:            inv.Quantity,
				Status:           StatusMissing,
			})
		}
	}

	return results
}

// matchOneScanParallel 并行匹配单个扫码记录
func (m *Matcher) matchOneScanParallel(scan ParsedScan, inventory []loader.InventoryItem, inventoryIndex map[string]*loader.InventoryItem, mapping *mapper.MappingTable) MatchResult {
	result := MatchResult{
		Status: StatusMissing,
	}

	// 优先使用解析后的 GTIN
	gtin := scan.GTIN
	if mapping != nil && gtin == "" {
		if mapped, ok := mapping.HisCodeToGTIN(scan.Code); ok {
			gtin = mapped
		}
	}

	// 查找匹配的库存记录 (GTIN + Batch + Location)
	key := buildKey(gtin, scan.Batch, scan.Location)
	if inv, ok := inventoryIndex[key]; ok {
		result.MatchedInventory = inv
		result.ExpectedQty = inv.Quantity
		result.ActualQty = inv.Quantity
		result.Delta = 0
		result.Status = StatusMatched
	} else {
		// 尝试只按 GTIN + Batch 查找（忽略位置）
		for _, inv := range inventory {
			if inv.GTIN == gtin && inv.BatchNumber == scan.Batch {
				result.MatchedInventory = &inv
				result.ExpectedQty = inv.Quantity
				result.ActualQty = inv.Quantity
				result.Status = StatusMatched
				break
			}
		}
	}

	return result
}

// MatchParallel 使用并行处理扫码记录（带缓冲通道）
func (m *Matcher) MatchParallel(scanRecords []loader.ScanRecord, inventory []loader.InventoryItem, mapping *mapper.MappingTable, workers int) []MatchResult {
	if workers <= 0 {
		workers = 4
	}

	// 先解析所有扫码记录
	type parsedResult struct {
		scan  loader.ScanRecord
		gtin  string
		batch string
	}

	parsedChan := make(chan parsedResult, len(scanRecords))
	wg := sync.WaitGroup{}

	// 启动解析 workers
	tasks := make(chan loader.ScanRecord, len(scanRecords))
	for _, scan := range scanRecords {
		tasks <- scan
	}
	close(tasks)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for scan := range tasks {
				gtin := scan.Code
				batch := ""
				// 简单解析：从 code 中提取 GTIN 和 batch
				// 这里假设 code 格式已经简化处理
				pr := parsedResult{
					scan:  scan,
					gtin:  gtin,
					batch: batch,
				}
				parsedChan <- pr
			}
		}()
	}

	go func() {
		wg.Wait()
		close(parsedChan)
	}()

	var parsedScans []ParsedScan
	for pr := range parsedChan {
		parsedScans = append(parsedScans, ParsedScan{
			Code:     pr.scan.Code,
			Location: pr.scan.Location,
			GTIN:     pr.gtin,
			Batch:    pr.batch,
		})
	}

	// 使用并行匹配
	return m.MatchWithParsedParallel(parsedScans, inventory, mapping, workers)
}
