package main
import (
 laravel "go.laravel.com"
 "go.laravel.com/config"
 "go.laravel.com/routing"
 "go.laravel.com/web"
)
func main() {
 laravel.Run(laravel.Options{Routes:laravel.Routes{API:api,Health:"/up"}})
}
func api(route *routing.Router, _ *config.Config) {
 route.Get("/version",func(*web.Request)*web.Response{return web.JSON(map[string]string{"laravel":laravel.Version})})
 route.Get("/workflows",func(*web.Request)*web.Response{return web.JSON(process(samples))})
}
