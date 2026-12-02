package cosmos

// Item は Cosmos DB に保存する商品を表す。
type Item struct {
	Id           string  `json:"id"`        // 同じ論理パーティション内で商品を一意に識別する ID
	PartitionKey string  `json:"pk"`        // コンテナのパーティションキーパス /pk に対応する値
	Category     string  `json:"category"`  // 商品カテゴリ
	Name         string  `json:"name"`      // 商品名
	Quantity     int     `json:"quantity"`  // 在庫数
	Price        float32 `json:"price"`     // 商品の単価
	Clearance    bool    `json:"clearance"` // 在庫処分セールの対象かどうか
}
