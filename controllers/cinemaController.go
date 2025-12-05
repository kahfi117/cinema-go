package controllers

import (
	. "formative-13/configs"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Cinema struct {
	ID       string  `json:"id" form:"id" db:"id"`
	Name     string  `json:"name" form:"name" db:"name"`
	Location string  `json:"location" form:"location" db:"location"`
	Rating   float64 `json:"rating" form:"rating" db:"rating"`
}

type APIResponse struct {
	Message string      `json:"message"`
	Code    int         `json:"code"`
	Data    interface{} `json:"data"`
}

func CreateCinema(ctx *gin.Context) {
	var newCinema Cinema

	if err := ctx.ShouldBind(&newCinema); err != nil {
		ctx.JSON(http.StatusBadRequest, APIResponse{
			Message: "Invalid Input",
			Code:    http.StatusBadRequest,
			Data:    err.Error(),
		})
		return
	}

	// validation
	if newCinema.Name == "" {
		ctx.JSON(http.StatusBadRequest, APIResponse{
			Message: "Name cannot be empty",
			Code:    http.StatusBadRequest,
			Data:    nil,
		})
		return
	}

	if newCinema.Location == "" {
		ctx.JSON(http.StatusBadRequest, APIResponse{
			Message: "Location cannot be empty",
			Code:    http.StatusBadRequest,
			Data:    nil,
		})
		return
	}

	// insert data to database
	err := DB.QueryRow(
		`INSERT INTO cinemas (name, location, rating)
         VALUES ($1, $2, $3) RETURNING id`,
		newCinema.Name,
		newCinema.Location,
		newCinema.Rating,
	).Scan(&newCinema.ID)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, APIResponse{
			Message: "Failed to insert cinema",
			Code:    http.StatusInternalServerError,
			Data:    err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, APIResponse{
		Message: "Cinema created successfully",
		Code:    http.StatusCreated,
		Data:    newCinema,
	})
}

func GetAllCinemas(ctx *gin.Context) {
	rows, err := DB.Query(
		`SELECT id, name, location, rating FROM cinemas`,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, APIResponse{
			Message: "Failed to fetch cinemas",
			Code:    http.StatusInternalServerError,
			Data:    err.Error(),
		})
		return
	}
	defer rows.Close()

	var cinemas []Cinema

	for rows.Next() {
		var c Cinema
		if err := rows.Scan(&c.ID, &c.Name, &c.Location, &c.Rating); err != nil {
			ctx.JSON(http.StatusInternalServerError, APIResponse{
				Message: "Failed to scan cinema data",
				Code:    http.StatusInternalServerError,
				Data:    err.Error(),
			})
			return
		}
		cinemas = append(cinemas, c)
	}

	ctx.JSON(http.StatusOK, APIResponse{
		Message: "Cinemas fetched successfully",
		Code:    http.StatusOK,
		Data:    cinemas,
	})
}

func GetCinemaByID(ctx *gin.Context) {
	id := ctx.Param("id")
	var cinema Cinema

	err := DB.QueryRow(
		`SELECT id, name, location, rating FROM cinemas WHERE id = $1`,
		id,
	).Scan(&cinema.ID, &cinema.Name, &cinema.Location, &cinema.Rating)

	if err != nil {
		ctx.JSON(http.StatusNotFound, APIResponse{
			Message: "Cinema not found",
			Code:    http.StatusNotFound,
			Data:    err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, APIResponse{
		Message: "Cinema fetched successfully",
		Code:    http.StatusOK,
		Data:    cinema,
	})
}

func UpdateCinema(ctx *gin.Context) {
	id := ctx.Param("id")
	var updatedCinema Cinema

	if err := ctx.ShouldBind(&updatedCinema); err != nil {
		ctx.JSON(http.StatusBadRequest, APIResponse{
			Message: "Invalid Input",
			Code:    http.StatusBadRequest,
			Data:    err.Error(),
		})
		return
	}

	// get old data
	var existingCinema Cinema
	err := DB.QueryRow(
		`SELECT id, name, location, rating FROM cinemas WHERE id = $1`,
		id,
	).Scan(&existingCinema.ID, &existingCinema.Name, &existingCinema.Location, &existingCinema.Rating)

	if err != nil {
		ctx.JSON(http.StatusNotFound, APIResponse{
			Message: "Cinema not found",
			Code:    http.StatusNotFound,
			Data:    err.Error(),
		})
		return
	}

	if updatedCinema.Name == "" {
		updatedCinema.Name = existingCinema.Name
	}
	if updatedCinema.Location == "" {
		updatedCinema.Location = existingCinema.Location
	}
	if updatedCinema.Rating == 0 {
		updatedCinema.Rating = existingCinema.Rating
	}

	// update data in database
	result, err := DB.Exec(
		`UPDATE cinemas SET name = $1, location = $2, rating = $3, updated_at = NOW() WHERE id = $4`,
		updatedCinema.Name,
		updatedCinema.Location,
		updatedCinema.Rating,
		id,
	)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, APIResponse{
			Message: "Failed to update cinema",
			Code:    http.StatusInternalServerError,
			Data:    err.Error(),
		})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		ctx.JSON(http.StatusNotFound, APIResponse{
			Message: "Cinema not found",
			Code:    http.StatusNotFound,
			Data:    nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, APIResponse{
		Message: "Cinema updated successfully",
		Code:    http.StatusOK,
		Data:    updatedCinema,
	})
}

func DeleteCinema(ctx *gin.Context) {
	id := ctx.Param("id")

	result, err := DB.Exec(
		`DELETE FROM cinemas WHERE id = $1`,
		id,
	)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, APIResponse{
			Message: "Failed to delete cinema",
			Code:    http.StatusInternalServerError,
			Data:    err.Error(),
		})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		ctx.JSON(http.StatusNotFound, APIResponse{
			Message: "Cinema not found",
			Code:    http.StatusNotFound,
			Data:    nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, APIResponse{
		Message: "Cinema deleted successfully",
		Code:    http.StatusOK,
		Data:    nil,
	})
}
