package main

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

// ========== 知识库 - 公开接口 ==========

func getKnowledgeCategories(c *gin.Context) {
	rows, _ := db.Query(`SELECT id, name, description, sort, created_at FROM knowledge_categories ORDER BY sort ASC, id ASC`)
	defer rows.Close()
	var cats []map[string]interface{}
	for rows.Next() {
		var id, sort int
		var name, desc, createdAt string
		rows.Scan(&id, &name, &desc, &sort, &createdAt)
		// 统计文章数
		var count int
		db.QueryRow(`SELECT COUNT(*) FROM knowledge_articles WHERE category_id=? AND status='published'`, id).Scan(&count)
		cats = append(cats, map[string]interface{}{
			"id": id, "name": name, "description": desc,
			"sort": sort, "article_count": count, "created_at": createdAt,
		})
	}
	if cats == nil {
		cats = []map[string]interface{}{}
	}
	c.JSON(200, Response{Code: 0, Data: cats})
}

func getKnowledgeArticles(c *gin.Context) {
	categoryID := c.Query("category_id")
	var rows *sql.Rows
	if categoryID != "" {
		rows, _ = db.Query(`SELECT id, category_id, title, COALESCE(summary,''), view_count, created_at FROM knowledge_articles WHERE category_id=? AND status='published' ORDER BY sort ASC, id DESC`, categoryID)
	} else {
		rows, _ = db.Query(`SELECT id, category_id, title, COALESCE(summary,''), view_count, created_at FROM knowledge_articles WHERE status='published' ORDER BY sort ASC, id DESC`)
	}
	defer rows.Close()
	var articles []map[string]interface{}
	for rows.Next() {
		var id, catID, viewCount int
		var title, summary, createdAt string
		rows.Scan(&id, &catID, &title, &summary, &viewCount, &createdAt)
		articles = append(articles, map[string]interface{}{
			"id": id, "category_id": catID, "title": title,
			"summary": summary, "view_count": viewCount, "created_at": createdAt,
		})
	}
	if articles == nil {
		articles = []map[string]interface{}{}
	}
	c.JSON(200, Response{Code: 0, Data: articles})
}

func getKnowledgeArticle(c *gin.Context) {
	id := c.Param("id")
	var article struct {
		ID         int    `json:"id"`
		CategoryID int    `json:"category_id"`
		Title      string `json:"title"`
		Content    string `json:"content"`
		Summary    string `json:"summary"`
		ViewCount  int    `json:"view_count"`
		CreatedAt  string `json:"created_at"`
	}
	err := db.QueryRow(`SELECT id, category_id, title, content, COALESCE(summary,''), view_count, created_at FROM knowledge_articles WHERE id=? AND status='published'`, id).Scan(
		&article.ID, &article.CategoryID, &article.Title, &article.Content, &article.Summary, &article.ViewCount, &article.CreatedAt)
	if err != nil {
		c.JSON(404, Response{Code: 404, Message: "文章不存在"})
		return
	}
	// 增加浏览量
	db.Exec(`UPDATE knowledge_articles SET view_count=view_count+1 WHERE id=?`, id)
	c.JSON(200, Response{Code: 0, Data: article})
}

// ========== 知识库 - 管理接口 ==========

func adminGetKnowledgeCategories(c *gin.Context) {
	rows, _ := db.Query(`SELECT id, name, description, sort, created_at FROM knowledge_categories ORDER BY sort ASC, id ASC`)
	defer rows.Close()
	var cats []map[string]interface{}
	for rows.Next() {
		var id, sort int
		var name, desc, createdAt string
		rows.Scan(&id, &name, &desc, &sort, &createdAt)
		var count int
		db.QueryRow(`SELECT COUNT(*) FROM knowledge_articles WHERE category_id=?`, id).Scan(&count)
		cats = append(cats, map[string]interface{}{
			"id": id, "name": name, "description": desc,
			"sort": sort, "article_count": count, "created_at": createdAt,
		})
	}
	if cats == nil {
		cats = []map[string]interface{}{}
	}
	c.JSON(200, Response{Code: 0, Data: cats})
}

func adminCreateKnowledgeCategory(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
		Sort        int    `json:"sort"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	now := nowStr()
	result, err := db.Exec(`INSERT INTO knowledge_categories (name, description, sort, created_at) VALUES (?,?,?,?)`,
		req.Name, req.Description, req.Sort, now)
	if err != nil {
		c.JSON(500, Response{Code: 500, Message: "创建失败"})
		return
	}
	id, _ := result.LastInsertId()
	c.JSON(200, Response{Code: 0, Data: map[string]interface{}{"id": id}, Message: "分类已创建"})
}

func adminUpdateKnowledgeCategory(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
		Sort        int    `json:"sort"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	db.Exec(`UPDATE knowledge_categories SET name=?, description=?, sort=? WHERE id=?`,
		req.Name, req.Description, req.Sort, id)
	c.JSON(200, Response{Code: 0, Message: "分类已更新"})
}

func adminDeleteKnowledgeCategory(c *gin.Context) {
	id := c.Param("id")
	db.Exec(`DELETE FROM knowledge_articles WHERE category_id=?`, id)
	db.Exec(`DELETE FROM knowledge_categories WHERE id=?`, id)
	c.JSON(200, Response{Code: 0, Message: "分类已删除"})
}

func adminGetKnowledgeArticles(c *gin.Context) {
	page, pageSize, offset := getPagination(c)
	categoryID := c.Query("category_id")
	var total int
	var rows *sql.Rows
	if categoryID != "" {
		db.QueryRow(`SELECT COUNT(*) FROM knowledge_articles WHERE category_id=?`, categoryID).Scan(&total)
		rows, _ = db.Query(`SELECT id, category_id, title, COALESCE(summary,''), status, view_count, sort, created_at FROM knowledge_articles WHERE category_id=? ORDER BY sort ASC, id DESC LIMIT ? OFFSET ?`, categoryID, pageSize, offset)
	} else {
		db.QueryRow(`SELECT COUNT(*) FROM knowledge_articles`).Scan(&total)
		rows, _ = db.Query(`SELECT id, category_id, title, COALESCE(summary,''), status, view_count, sort, created_at FROM knowledge_articles ORDER BY sort ASC, id DESC LIMIT ? OFFSET ?`, pageSize, offset)
	}
	defer rows.Close()
	var articles []map[string]interface{}
	for rows.Next() {
		var id, catID, viewCount, sort int
		var title, summary, status, createdAt string
		rows.Scan(&id, &catID, &title, &summary, &status, &viewCount, &sort, &createdAt)
		articles = append(articles, map[string]interface{}{
			"id": id, "category_id": catID, "title": title, "summary": summary,
			"status": status, "view_count": viewCount, "sort": sort, "created_at": createdAt,
		})
	}
	if articles == nil {
		articles = []map[string]interface{}{}
	}
	c.JSON(200, PaginatedResponse{Code: 0, Data: articles, Total: total, Page: page, PageSize: pageSize})
}

func adminCreateKnowledgeArticle(c *gin.Context) {
	var req struct {
		CategoryID int    `json:"category_id" binding:"required"`
		Title      string `json:"title" binding:"required"`
		Content    string `json:"content" binding:"required"`
		Summary    string `json:"summary"`
		Status     string `json:"status"`
		Sort       int    `json:"sort"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	if req.Status == "" {
		req.Status = "published"
	}
	now := nowStr()
	result, err := db.Exec(`INSERT INTO knowledge_articles (category_id, title, content, summary, status, sort, view_count, created_at, updated_at) VALUES (?,?,?,?,?,?,0,?,?)`,
		req.CategoryID, req.Title, req.Content, req.Summary, req.Status, req.Sort, now, now)
	if err != nil {
		c.JSON(500, Response{Code: 500, Message: "创建失败"})
		return
	}
	id, _ := result.LastInsertId()
	c.JSON(200, Response{Code: 0, Data: map[string]interface{}{"id": id}, Message: "文章已创建"})
}

func adminUpdateKnowledgeArticle(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		CategoryID int    `json:"category_id"`
		Title      string `json:"title"`
		Content    string `json:"content"`
		Summary    string `json:"summary"`
		Status     string `json:"status"`
		Sort       int    `json:"sort"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	now := nowStr()
	db.Exec(`UPDATE knowledge_articles SET category_id=?, title=?, content=?, summary=?, status=?, sort=?, updated_at=? WHERE id=?`,
		req.CategoryID, req.Title, req.Content, req.Summary, req.Status, req.Sort, now, id)
	c.JSON(200, Response{Code: 0, Message: "文章已更新"})
}

func adminDeleteKnowledgeArticle(c *gin.Context) {
	id := c.Param("id")
	db.Exec(`DELETE FROM knowledge_articles WHERE id=?`, id)
	c.JSON(200, Response{Code: 0, Message: "文章已删除"})
}
