package facecheck

// CompareResult 人脸比对结果（与 face_check/main.go 输出字段对齐）
type CompareResult struct {
	OK bool `json:"ok"`

	Score           float64 `json:"score"`            // 0-100，越大越像
	Distance        float64 `json:"distance"`         // 欧氏距离（sqrt）
	DistanceSquared float64 `json:"distance_squared"` // squared euclidean distance（sq）
	IsPersonOne     bool    `json:"is_person_one"`

	NumFaces1 int    `json:"num_faces_1"`
	NumFaces2 int    `json:"num_faces_2"`
	BBox1     [4]int `json:"bbox_1,omitempty"` // x0,y0,x1,y1
	BBox2     [4]int `json:"bbox_2,omitempty"`
	Mode      string `json:"mode"`
	Backend   string `json:"backend"`
}

