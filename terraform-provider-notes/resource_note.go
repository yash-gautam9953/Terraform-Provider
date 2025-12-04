package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// -------------------------------------------
// NOTE STRUCT (JSON map karne ke liye)
// -------------------------------------------
type Note struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

// -------------------------------------------
// RESOURCE SCHEMA
// -------------------------------------------
// Ye Terraform ko batata hai ki resource ke andar kaunse fields honge.
func resourceNote() *schema.Resource {
	return &schema.Resource{
		Create: resourceNoteCreate, // jab resource create hoga
		Read:   resourceNoteRead,   // jab state refresh hogi
		Update: resourceNoteUpdate, // jab user fields change karega
		Delete: resourceNoteDelete, // jab resource destroy hoga

		Schema: map[string]*schema.Schema{
			"title": {
				Type:     schema.TypeString,
				Required: true,
			},
			"content": {
				Type:     schema.TypeString,
				Required: true,
			},
			"note_id": {
				Type:     schema.TypeInt,
				Computed: true, // user nahi dega, API generate karega
			},
		},
	}
}

// -------------------------------------------
// HELPER: Provider config extract karna
// -------------------------------------------
func getConfig(m interface{}) *Config {
	return m.(*Config)
}

// -------------------------------------------
// CREATE: Terraform → API (POST /notes)
// -------------------------------------------
func resourceNoteCreate(d *schema.ResourceData, m interface{}) error {
	cfg := getConfig(m)

	// Request body
	body := map[string]string{
		"title":   d.Get("title").(string),
		"content": d.Get("content").(string),
	}

	jsonBody, _ := json.Marshal(body)

	resp, err := cfg.Client.Post(cfg.APIBaseURL+"/notes", "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		msg, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error: %s", msg)
	}

	// Response ko Note struct me map karo
	var note Note
	json.NewDecoder(resp.Body).Decode(&note)

	// Terraform me resource ID set karo
	d.SetId(fmt.Sprintf("%d", note.ID))
	d.Set("note_id", note.ID)

	return resourceNoteRead(d, m)
}

// -------------------------------------------
// READ: API → Terraform state
// -------------------------------------------
func resourceNoteRead(d *schema.ResourceData, m interface{}) error {
	cfg := getConfig(m)

	id := d.Id()

	resp, err := cfg.Client.Get(cfg.APIBaseURL + "/notes/" + id)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// 404 => resource delete ho chuka hai
	if resp.StatusCode == http.StatusNotFound {
		d.SetId("") // Terraform state se hata do
		return nil
	}

	var note Note
	json.NewDecoder(resp.Body).Decode(&note)

	// State update karo
	d.Set("title", note.Title)
	d.Set("content", note.Content)
	d.Set("note_id", note.ID)

	return nil
}

// -------------------------------------------
// UPDATE: Terraform → API (PUT /notes/:id)
// -------------------------------------------
func resourceNoteUpdate(d *schema.ResourceData, m interface{}) error {
	cfg := getConfig(m)

	body := map[string]string{
		"title":   d.Get("title").(string),
		"content": d.Get("content").(string),
	}

	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest(http.MethodPut, cfg.APIBaseURL+"/notes/"+d.Id(), bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	resp, err := cfg.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return resourceNoteRead(d, m)
}

// -------------------------------------------
// DELETE: Terraform → API (DELETE /notes/:id)
// -------------------------------------------
func resourceNoteDelete(d *schema.ResourceData, m interface{}) error {
	cfg := getConfig(m)

	req, _ := http.NewRequest(http.MethodDelete, cfg.APIBaseURL+"/notes/"+d.Id(), nil)
	resp, err := cfg.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Terraform state se ID hata do
	d.SetId("")

	return nil
}
