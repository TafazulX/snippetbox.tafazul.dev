package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)
func (app *Application) home(w http.ResponseWriter,r *http.Request){
	w.Header().Add("server","Go")
	files:=[]string{
"./ui/html/base.tmpl.html",
"./ui/html/partials/nav.tmpl.html",
"./ui/html/pages/home.tmpl.html",


	}
	ts,err :=template.ParseFiles(files...)
	if err!=nil{
    app.serverError(w, r, err)
	  http.Error(w,"inter server error",http.StatusInternalServerError)
	}
	err=ts.ExecuteTemplate(w,"base",nil)
	if err!=nil{
	app.serverError(w, r, err)
	    http.Error(w,"inter server error",http.StatusInternalServerError)
	}
}
func (app *Application) snippetView(w http.ResponseWriter,r *http.Request){
	id, err:=strconv.Atoi(r.PathValue("id"))
	if err != nil || id<1{
		http.NotFound(w,r)
		return
	}
	msg:=fmt.Sprintf("display a specific id %d...",id)
	w.Write([]byte(msg))
}
func (app *Application) snippetCreate(w http.ResponseWriter,r *http.Request){
	w.Write([]byte("display a form creating a new snippet..."))
}
func (app *Application) snippetCreatePost(w http.ResponseWriter,r *http.Request){
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("save a new snippet"))
}
