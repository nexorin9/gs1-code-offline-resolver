package loader

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// ProgressBar 进度条结构
type ProgressBar struct {
	Total     int
	Completed int
	BarWidth  int
	mu        sync.Mutex
}

// NewProgressBar 创建新的进度条
func NewProgressBar(total int) *ProgressBar {
	return &ProgressBar{
		Total:    total,
		BarWidth: 40,
	}
}

// Increment 增加已完成计数并刷新显示
func (p *ProgressBar) Increment() {
	p.mu.Lock()
	p.Completed++
	p.mu.Unlock()
}

// SetCompleted 设置已完成数量
func (p *ProgressBar) SetCompleted(completed int) {
	p.mu.Lock()
	p.Completed = completed
	p.mu.Unlock()
}

// String 返回进度条字符串表示
func (p *ProgressBar) String() string {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.Total == 0 {
		return fmt.Sprintf("[%s] 0/0 (0%%)", strings.Repeat(" ", p.BarWidth))
	}

	percentage := float64(p.Completed) / float64(p.Total)
	filled := int(percentage * float64(p.BarWidth))
	empty := p.BarWidth - filled

	bar := strings.Repeat("█", filled) + strings.Repeat("░", empty)
	return fmt.Sprintf("[%s] %d/%d (%d%%)", bar, p.Completed, p.Total, int(percentage*100))
}

// Percentage 返回当前百分比
func (p *ProgressBar) Percentage() int {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.Total == 0 {
		return 0
	}
	return int(float64(p.Completed) / float64(p.Total) * 100)
}

// LoadScanRecordsWithProgress 从 CSV 文件加载扫码记录（带进度显示）
func (l *CSVLoader) LoadScanRecordsWithProgress(filePath string, callback func(*ProgressBar)) ([]ScanRecord, error) {
	records, err := l.detectEncodingAndRead(filePath)
	if err != nil {
		return nil, err
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("file has no data rows")
	}

	// 解析表头
	header := records[0]

	// 尝试常见列名变体
	codeCol := l.findColumn(header, "Code", "追溯码", "码", "条码")
	scanTimeCol := l.findColumn(header, "ScanTime", "扫码时间", "时间")
	locationCol := l.findColumn(header, "Location", "库位", "位置")
	operatorCol := l.findColumn(header, "Operator", "操作员", "操作人")

	dataRows := records[1:]
	progress := NewProgressBar(len(dataRows))

	var scanRecords []ScanRecord
	for i, row := range dataRows {
		if len(row) == 0 || isEmptyRow(row) {
			continue
		}

		record := ScanRecord{}

		if codeCol >= 0 && codeCol < len(row) {
			record.Code = strings.TrimSpace(row[codeCol])
		}
		if scanTimeCol >= 0 && scanTimeCol < len(row) {
			record.ScanTime = l.parseTime(strings.TrimSpace(row[scanTimeCol]))
		}
		if locationCol >= 0 && locationCol < len(row) {
			record.Location = strings.TrimSpace(row[locationCol])
		}
		if operatorCol >= 0 && operatorCol < len(row) {
			record.Operator = strings.TrimSpace(row[operatorCol])
		}

		// 跳过空记录
		if record.Code == "" {
			progress.SetCompleted(i + 1)
			continue
		}

		scanRecords = append(scanRecords, record)
		progress.SetCompleted(i + 1)

		// 每 100 条记录触发一次回调
		if callback != nil && (i+1)%100 == 0 {
			callback(progress)
		}
	}

	// 最后一次回调
	if callback != nil {
		callback(progress)
	}

	return scanRecords, nil
}

// LoadInventoryWithProgress 从 CSV 文件加载库存台账（带进度显示）
func (l *CSVLoader) LoadInventoryWithProgress(filePath string, callback func(*ProgressBar)) ([]InventoryItem, error) {
	records, err := l.detectEncodingAndRead(filePath)
	if err != nil {
		return nil, err
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("file has no data rows")
	}

	// 解析表头
	header := records[0]

	// 尝试常见列名变体
	gtinCol := l.findColumn(header, "GTIN", "商品码", "物资编码")
	batchCol := l.findColumn(header, "BatchNumber", "批次号", "批次", "Batch")
	quantityCol := l.findColumn(header, "Quantity", "数量", "Qty", "库存")
	locationCol := l.findColumn(header, "Location", "库位", "位置")
	receivedCol := l.findColumn(header, "ReceivedDate", "到货日期", "收货日期", "入库日期")

	dataRows := records[1:]
	progress := NewProgressBar(len(dataRows))

	var items []InventoryItem
	for i, row := range dataRows {
		if len(row) == 0 || isEmptyRow(row) {
			continue
		}

		item := InventoryItem{}

		if gtinCol >= 0 && gtinCol < len(row) {
			item.GTIN = strings.TrimSpace(row[gtinCol])
		}
		if batchCol >= 0 && batchCol < len(row) {
			item.BatchNumber = strings.TrimSpace(row[batchCol])
		}
		if quantityCol >= 0 && quantityCol < len(row) {
			item.Quantity = l.parseInt(strings.TrimSpace(row[quantityCol]))
		}
		if locationCol >= 0 && locationCol < len(row) {
			item.Location = strings.TrimSpace(row[locationCol])
		}
		if receivedCol >= 0 && receivedCol < len(row) {
			item.ReceivedDate = l.parseTime(strings.TrimSpace(row[receivedCol]))
		}

		// 跳过空记录
		if item.GTIN == "" {
			progress.SetCompleted(i + 1)
			continue
		}

		items = append(items, item)
		progress.SetCompleted(i + 1)

		// 每 100 条记录触发一次回调
		if callback != nil && (i+1)%100 == 0 {
			callback(progress)
		}
	}

	// 最后一次回调
	if callback != nil {
		callback(progress)
	}

	return items, nil
}

// PrintProgress 打印进度到控制台（带 ANSI 颜色支持）
func PrintProgress(p *ProgressBar) {
	fmt.Printf("\r%s", p.String())
}

// ClearProgress 清除进度行
func ClearProgress() {
	fmt.Print("\r" + strings.Repeat(" ", 80))
}

// ProgressCallback 进度回调函数类型
type ProgressCallback func(*ProgressBar)

// RealTimeProgressTracker 实时进度追踪器
type RealTimeProgressTracker struct {
	bar       *ProgressBar
	startTime time.Time
	callback  ProgressCallback
	ticker    *time.Ticker
	done      chan struct{}
}

// NewRealTimeProgressTracker 创建实时进度追踪器
func NewRealTimeProgressTracker(total int, callback ProgressCallback) *RealTimeProgressTracker {
	return &RealTimeProgressTracker{
		bar:       NewProgressBar(total),
		startTime: time.Now(),
		callback:  callback,
		ticker:    time.NewTicker(200 * time.Millisecond),
		done:      make(chan struct{}),
	}
}

// Start 开始进度追踪
func (t *RealTimeProgressTracker) Start() {
	go func() {
		for {
			select {
			case <-t.ticker.C:
				t.callback(t.bar)
			case <-t.done:
				return
			}
		}
	}()
}

// Stop 停止进度追踪
func (t *RealTimeProgressTracker) Stop() {
	close(t.done)
	t.ticker.Stop()
	// 确保最终状态被显示
	t.callback(t.bar)
}

// Increment 增加进度
func (t *RealTimeProgressTracker) Increment() {
	t.bar.Increment()
}

// SetCompleted 设置完成数量
func (t *RealTimeProgressTracker) SetCompleted(completed int) {
	t.bar.SetCompleted(completed)
}

// PrintProgressToFile 打印进度到文件（用于日志）
func PrintProgressToFile(p *ProgressBar, f *os.File) {
	f.WriteString(fmt.Sprintf("[%s] %d/%d (%d%%)\n",
		strings.Repeat("█", p.Percentage()*p.BarWidth/100)+strings.Repeat("░", p.BarWidth-p.Percentage()*p.BarWidth/100),
		p.Completed, p.Total, p.Percentage()))
}
