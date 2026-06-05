package handlers

import (
	"lighthouse-maintenance/database"
	"lighthouse-maintenance/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetLighthouses(c *gin.Context) {
	var lighthouses []models.Lighthouse
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	var total int64
	database.DB.Model(&models.Lighthouse{}).Count(&total)

	offset := (page - 1) * perPage
	if err := database.DB.Offset(offset).Limit(perPage).Order("id ASC").Find(&lighthouses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(500, "查询灯塔列表失败"))
		return
	}

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Code:    0,
		Message: "success",
		Data:    lighthouses,
		Total:   total,
		Page:    page,
		PerPage: perPage,
	})
}

func GetLighthouse(c *gin.Context) {
	id := c.Param("id")
	var lighthouse models.Lighthouse
	if err := database.DB.First(&lighthouse, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse(404, "灯塔不存在"))
		return
	}

	var equipments []models.Equipment
	database.DB.Where("lighthouse_id = ?", id).Find(&equipments)

	c.JSON(http.StatusOK, models.SuccessResponse(gin.H{
		"lighthouse": lighthouse,
		"equipments": equipments,
	}))
}

func CreateLighthouse(c *gin.Context) {
	var lighthouse models.Lighthouse
	if err := c.ShouldBindJSON(&lighthouse); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "请求参数错误: "+err.Error()))
		return
	}
	if err := database.DB.Create(&lighthouse).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(500, "创建灯塔失败"))
		return
	}
	c.JSON(http.StatusCreated, models.SuccessResponse(lighthouse))
}

func UpdateLighthouse(c *gin.Context) {
	id := c.Param("id")
	var lighthouse models.Lighthouse
	if err := database.DB.First(&lighthouse, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse(404, "灯塔不存在"))
		return
	}
	if err := c.ShouldBindJSON(&lighthouse); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "请求参数错误: "+err.Error()))
		return
	}
	if err := database.DB.Save(&lighthouse).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(500, "更新灯塔失败"))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(lighthouse))
}

func DeleteLighthouse(c *gin.Context) {
	id := c.Param("id")
	var lighthouse models.Lighthouse
	if err := database.DB.First(&lighthouse, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse(404, "灯塔不存在"))
		return
	}
	if err := database.DB.Delete(&lighthouse).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(500, "删除灯塔失败"))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(nil))
}
