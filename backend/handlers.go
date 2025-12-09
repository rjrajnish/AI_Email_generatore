package main
import ("context"; "encoding/json"; "log"; "net/http"; "time"; "github.com/gorilla/mux")
type GenerateRequest struct { TemplateID string ` + "`json:"templateId"`" + ` Variables map[string]string ` + "`json:"variables"`" + ` Options map[string]any ` + "`json:"options,omitempty"`" + ` }
type GenerateResponse struct { Output string ` + "`json:"output"`" + ` }
func RegisterV1Routes(r *mux.Router, store *MongoStore, gem *GeminiClient) {
  r.HandleFunc("/templates", func(w http.ResponseWriter, req *http.Request){
    category := req.URL.Query().Get("category")
    ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second); defer cancel()
    tpls, err := store.Templates(ctx, category); if err!=nil { http.Error(w, "failed", http.StatusInternalServerError); return }
    json.NewEncoder(w).Encode(tpls)
  }).Methods("GET")
  r.HandleFunc("/templates/{id}", func(w http.ResponseWriter, req *http.Request){
    vars := mux.Vars(req); id := vars["id"]; ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second); defer cancel()
    t, err := store.GetTemplateByID(ctx, id); if err!=nil { http.Error(w, "failed", http.StatusInternalServerError); return }
    if t==nil { http.Error(w, "not found", http.StatusNotFound); return }; json.NewEncoder(w).Encode(t)
  }).Methods("GET")
  r.HandleFunc("/templates", func(w http.ResponseWriter, req *http.Request){
    var t TemplateMeta; if err := json.NewDecoder(req.Body).Decode(&t); err!=nil { http.Error(w, "invalid", http.StatusBadRequest); return }
    ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second); defer cancel(); if err := store.SaveTemplate(ctx, &t); err!=nil { http.Error(w, "failed save", http.StatusInternalServerError); return }
    json.NewEncoder(w).Encode(t)
  }).Methods("POST")
  r.HandleFunc("/generate", func(w http.ResponseWriter, req *http.Request){
    var gr GenerateRequest; if err := json.NewDecoder(req.Body).Decode(&gr); err!=nil { http.Error(w, "invalid", http.StatusBadRequest); return }
    ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second); defer cancel()
    tmpl, err := store.GetTemplateByID(ctx, gr.TemplateID); if err!=nil || tmpl==nil { http.Error(w, "template not found", http.StatusBadRequest); return }
    rendered := tmpl.Draft; for k,v := range gr.Variables { rendered = replaceAll(rendered, "{{"+k+"}}", v); rendered = replaceAll(rendered, "{"+k+"}", v) }
    prompt := "Refine and expand the following email draft. Include a subject line and friendly closing:\n\n" + rendered
    ctx2, cancel2 := context.WithTimeout(req.Context(), 30*time.Second); defer cancel2()
    out, err := gem.Generate(ctx2, prompt, gr.Options); if err!=nil { log.Printf("gemini error: %v", err); http.Error(w, "generation failed", http.StatusInternalServerError); return }
    json.NewEncoder(w).Encode(GenerateResponse{Output: out})
  }).Methods("POST")
}
