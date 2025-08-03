package main

import (
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type User struct {
	ID       uint   `gorm:"primaryKey"`
	Username string `gorm:"unique"`
	Password string
	Token    string
}

type Item struct {
	ID    uint `gorm:"primaryKey"`
	Name  string
	Price float64
}

type Cart struct {
	ID     uint `gorm:"primaryKey"`
	UserID uint
	Items  []CartItem
}

type CartItem struct {
	ID     uint `gorm:"primaryKey"`
	CartID uint
	ItemID uint
}

type Order struct {
	ID     uint `gorm:"primaryKey"`
	UserID uint
	CartID uint
}

var db *gorm.DB

func main() {
	database, err := gorm.Open(sqlite.Open("shop.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database")
	}
	db = database
	db.AutoMigrate(&User{}, &Item{}, &Cart{}, &CartItem{}, &Order{})

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Authorization", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	r.POST("/users", createUser)
	r.GET("/users", listUsers)
	r.POST("/users/login", loginUser)

	r.POST("/items", createItem)
	r.GET("/items", listItems)

	auth := r.Group("/")
	auth.Use(authMiddleware)
	{
		auth.POST("/carts", addToCart)
		auth.GET("/carts", listCarts)
		auth.POST("/orders", createOrder)
		auth.GET("/orders", listOrders)
	}

	r.Run(":8080")
}

func createUser(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	db.Create(&user)
	c.JSON(http.StatusOK, user)
}

func listUsers(c *gin.Context) {
	var users []User
	db.Find(&users)
	c.JSON(http.StatusOK, users)
}

func loginUser(c *gin.Context) {
	var credentials User
	if err := c.ShouldBindJSON(&credentials); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user User
	db.Where("username = ? AND password = ?", credentials.Username, credentials.Password).First(&user)
	if user.ID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username/password"})
		return
	}

	user.Token = credentials.Username + "_token"
	db.Save(&user)
	c.JSON(http.StatusOK, gin.H{"token": user.Token})
}

func authMiddleware(c *gin.Context) {
	token := c.GetHeader("Authorization")
	var user User
	db.Where("token = ?", token).First(&user)
	if user.ID == 0 {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return
	}
	c.Set("user", user)
	c.Next()
}

func createItem(c *gin.Context) {
	var item Item
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	db.Create(&item)
	c.JSON(http.StatusOK, item)
}

func listItems(c *gin.Context) {
	var items []Item
	db.Find(&items)
	c.JSON(http.StatusOK, items)
}

func addToCart(c *gin.Context) {
	user := c.MustGet("user").(User)
	var item CartItem
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var cart Cart
	db.Where("user_id = ?", user.ID).FirstOrCreate(&cart, Cart{UserID: user.ID})
	item.CartID = cart.ID
	db.Create(&item)
	c.JSON(http.StatusOK, item)
}

func listCarts(c *gin.Context) {
	user := c.MustGet("user").(User)

	var cart Cart
	db.Where("user_id = ?", user.ID).First(&cart)

	if cart.ID == 0 {
		c.JSON(http.StatusOK, gin.H{"items": []interface{}{}})
		return
	}

	var cartItems []CartItem
	db.Where("cart_id = ?", cart.ID).Find(&cartItems)

	type CartItemDetail struct {
		ID       uint
		Name     string
		Price    float64
		Quantity int
	}

	var detailedItems []CartItemDetail
	for _, ci := range cartItems {
		var item Item
		db.First(&item, ci.ItemID)
		detailedItems = append(detailedItems, CartItemDetail{
			ID:       item.ID,
			Name:     item.Name,
			Price:    item.Price,
			Quantity: 1,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"cart_id": cart.ID,
		"items":   detailedItems,
	})
}

func createOrder(c *gin.Context) {
	user := c.MustGet("user").(User)
	var cart Cart
	db.Where("user_id = ?", user.ID).First(&cart)
	if cart.ID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cart not found"})
		return
	}
	order := Order{UserID: user.ID, CartID: cart.ID}
	db.Create(&order)
	c.JSON(http.StatusOK, order)
}

func listOrders(c *gin.Context) {
	user := c.MustGet("user").(User)

	var orders []Order
	db.Where("user_id = ?", user.ID).Find(&orders)

	type OrderDetail struct {
		OrderID uint
		Items   []Item
	}

	var response []OrderDetail

	for _, order := range orders {
		var cartItems []CartItem
		db.Where("cart_id = ?", order.CartID).Find(&cartItems)

		var items []Item
		for _, ci := range cartItems {
			var item Item
			db.First(&item, ci.ItemID)
			items = append(items, item)
		}

		response = append(response, OrderDetail{
			OrderID: order.ID,
			Items:   items,
		})
	}

	c.JSON(http.StatusOK, response)
}
