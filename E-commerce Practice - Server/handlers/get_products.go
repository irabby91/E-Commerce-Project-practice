package handlers

import (
	"e-commerce-practice/database"
	"e-commerce-practice/util"
	"net/http"
)

func GetProducts(w http.ResponseWriter, r *http.Request) {
	util.SendData(w, database.ProductList, 200)
}
