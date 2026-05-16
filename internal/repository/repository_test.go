package repository

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dataagent/desktop/internal/model"
)

func setupTestDB(t *testing.T) (*FileDB, func()) {
	tmpDir, err := os.MkdirTemp("", "dataagent-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	
	db, err := NewFileDB(tmpDir)
	if err != nil {
		os.RemoveAll(tmpDir)
		t.Fatalf("failed to create FileDB: %v", err)
	}
	
	cleanup := func() {
		os.RemoveAll(tmpDir)
	}
	
	return db, cleanup
}

func TestNewFileDB(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "dataagent-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)
	
	db, err := NewFileDB(tmpDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if db == nil {
		t.Fatal("NewFileDB returned nil")
	}
	if db.dataDir != tmpDir {
		t.Errorf("expected dataDir=%q, got %q", tmpDir, db.dataDir)
	}
	
	// Directory should exist
	if _, err := os.Stat(tmpDir); os.IsNotExist(err) {
		t.Error("data directory should exist")
	}
}

func TestNewFileDB_InvalidPath(t *testing.T) {
	// Try to create DB in a path that cannot be created (e.g., file as parent)
	tmpFile, err := os.CreateTemp("", "dataagent-file-*")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()
	
	// Try to create directory inside a file (should fail)
	invalidDir := filepath.Join(tmpFile.Name(), "subdir")
	_, err = NewFileDB(invalidDir)
	if err == nil {
		t.Error("expected error for invalid path")
	}
}

func TestFileDB_SaveAndLoad(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	type TestData struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Age  int    `json:"age"`
	}
	
	data := TestData{ID: "1", Name: "Test", Age: 25}
	err := db.Save("test-collection", "1", data)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	
	var loaded TestData
	err = db.Load("test-collection", "1", &loaded)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	
	if loaded.ID != data.ID || loaded.Name != data.Name || loaded.Age != data.Age {
		t.Errorf("loaded data mismatch: got %+v, want %+v", loaded, data)
	}
}

func TestFileDB_Load_NotFound(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	var loaded map[string]interface{}
	err := db.Load("test-collection", "nonexistent", &loaded)
	if err == nil {
		t.Error("expected error for non-existent record")
	}
}

func TestFileDB_Save_InvalidData(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	// Try to save data that can't be marshaled (channel)
	badData := make(chan int)
	err := db.Save("test-collection", "bad", badData)
	if err == nil {
		t.Error("expected error for non-marshalable data")
	}
}

func TestFileDB_Delete(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	data := map[string]string{"key": "value"}
	err := db.Save("test-collection", "1", data)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	
	err = db.Delete("test-collection", "1")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	
	var loaded map[string]string
	err = db.Load("test-collection", "1", &loaded)
	if err == nil {
		t.Error("expected error after deletion")
	}
}

func TestFileDB_Delete_NotFound(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	// Deleting non-existent should not error (os.Remove behavior)
	err := db.Delete("test-collection", "nonexistent")
	if err != nil {
		t.Logf("Delete non-existent returned error: %v", err)
	}
}

func TestFileDB_List(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	// Save multiple items
	for i := 1; i <= 3; i++ {
		err := db.Save("test-collection", string(rune('0'+i)), map[string]int{"num": i})
		if err != nil {
			t.Fatalf("Save failed: %v", err)
		}
	}
	
	ids, err := db.List("test-collection")
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	
	if len(ids) != 3 {
		t.Errorf("expected 3 IDs, got %d", len(ids))
	}
}

func TestFileDB_List_Empty(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	ids, err := db.List("nonexistent-collection")
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	
	if len(ids) != 0 {
		t.Errorf("expected 0 IDs, got %d", len(ids))
	}
}

func TestFileDB_ListAll(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	// Save items
	type Item struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	
	items := []Item{
		{ID: "1", Name: "First"},
		{ID: "2", Name: "Second"},
	}
	
	for _, item := range items {
		err := db.Save("items", item.ID, item)
		if err != nil {
			t.Fatalf("Save failed: %v", err)
		}
	}
	
	results, err := db.ListAll("items", func() interface{} { return &Item{} })
	if err != nil {
		t.Fatalf("ListAll failed: %v", err)
	}
	
	if len(results) != 2 {
		t.Errorf("expected 2 results, got %d", len(results))
	}
}

func TestFileDB_ConcurrentAccess(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	done := make(chan bool, 20)
	
	// Concurrent writes
	for i := 0; i < 10; i++ {
		go func(id int) {
			err := db.Save("concurrent", string(rune('a'+id)), map[string]int{"id": id})
			if err != nil {
				t.Errorf("concurrent save failed: %v", err)
			}
			done <- true
		}(i)
	}
	
	// Concurrent reads
	for i := 0; i < 10; i++ {
		go func() {
			_, err := db.List("concurrent")
			if err != nil {
				t.Errorf("concurrent list failed: %v", err)
			}
			done <- true
		}()
	}
	
	for i := 0; i < 20; i++ {
		<-done
	}
	
	ids, err := db.List("concurrent")
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	
	if len(ids) != 10 {
		t.Errorf("expected 10 items after concurrent writes, got %d", len(ids))
	}
}

func TestFileDB_GetDataDir(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	dir := db.GetDataDir()
	if dir == "" {
		t.Error("GetDataDir returned empty string")
	}
}

func TestDataDir(t *testing.T) {
	dir, err := DataDir()
	if err != nil {
		t.Fatalf("DataDir failed: %v", err)
	}
	if dir == "" {
		t.Error("DataDir returned empty string")
	}
	
	// Directory should exist
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Error("data directory should exist")
	}
}

func TestConnectionRepository(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	repo := NewConnectionRepository(db)
	
	// Test empty list
	profiles, err := repo.List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(profiles) != 0 {
		t.Errorf("expected 0 profiles, got %d", len(profiles))
	}
	
	// Test create
	profile := &model.ConnectionProfile{
		ID:     "conn-1",
		Name:   "Test Connection",
		DbType: "mysql",
		Host:   "localhost",
		Port:   3306,
	}
	
	err = repo.Create(profile)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	
	if profile.CreatedAt.IsZero() {
		t.Error("CreatedAt should be set")
	}
	
	// Test get
	got, err := repo.Get("conn-1")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.Name != "Test Connection" {
		t.Errorf("expected name 'Test Connection', got %q", got.Name)
	}
	
	// Test get not found
	_, err = repo.Get("nonexistent")
	if err == nil {
		t.Error("expected error for non-existent connection")
	}
	
	// Test list after create
	profiles, err = repo.List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(profiles) != 1 {
		t.Errorf("expected 1 profile, got %d", len(profiles))
	}
	
	// Test delete
	err = repo.Delete("conn-1")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	
	profiles, err = repo.List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(profiles) != 0 {
		t.Errorf("expected 0 profiles after delete, got %d", len(profiles))
	}
}

func TestQueryRepository(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	repo := NewQueryRepository(db)
	
	// Create sessions
	for i := 1; i <= 5; i++ {
		session := &model.QuerySession{
			ID:           "query-" + string(rune('0'+i)),
			ConnectionID: "conn-1",
			Status:       "success",
		}
		err := repo.Create(session)
		if err != nil {
			t.Fatalf("Create failed: %v", err)
		}
	}
	
	// Test list with limit
	sessions, err := repo.List("conn-1", 3)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(sessions) != 3 {
		t.Errorf("expected 3 sessions (limited), got %d", len(sessions))
	}
	
	// Test list for different connection
	sessions, err = repo.List("conn-2", 10)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(sessions) != 0 {
		t.Errorf("expected 0 sessions for different connection, got %d", len(sessions))
	}
	
	// Test get
	got, err := repo.Get("query-1")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.ConnectionID != "conn-1" {
		t.Errorf("expected connection ID 'conn-1', got %q", got.ConnectionID)
	}
	
	// Test delete old sessions
	err = repo.DeleteOldSessions(2)
	if err != nil {
		t.Fatalf("DeleteOldSessions failed: %v", err)
	}
	
	allIDs, err := db.List("queries")
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(allIDs) != 2 {
		t.Errorf("expected 2 sessions after cleanup, got %d", len(allIDs))
	}
}

func TestDashboardRepository(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	repo := NewDashboardRepository(db)
	
	// Test create
	dashboard := &model.Dashboard{
		ID:   "dash-1",
		Name: "Sales Dashboard",
	}
	
	err := repo.Create(dashboard)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	
	// Test get
	got, err := repo.Get("dash-1")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.Name != "Sales Dashboard" {
		t.Errorf("expected name 'Sales Dashboard', got %q", got.Name)
	}
	
	// Test update
	got.Name = "Updated Dashboard"
	err = repo.Update(got)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	
	updated, err := repo.Get("dash-1")
	if err != nil {
		t.Fatalf("Get after update failed: %v", err)
	}
	if updated.Name != "Updated Dashboard" {
		t.Errorf("expected updated name, got %q", updated.Name)
	}
	if updated.UpdatedAt.IsZero() {
		t.Error("UpdatedAt should be set after update")
	}
	
	// Test list (sorted by updated_at desc)
	dashboard2 := &model.Dashboard{
		ID:   "dash-2",
		Name: "Second Dashboard",
	}
	repo.Create(dashboard2)
	
	list, err := repo.List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("expected 2 dashboards, got %d", len(list))
	}
	
	// Test delete
	err = repo.Delete("dash-1")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	
	_, err = repo.Get("dash-1")
	if err == nil {
		t.Error("expected error after delete")
	}
}

func TestKeyringService(t *testing.T) {
	// Use a temp directory for testing
	tmpDir, err := os.MkdirTemp("", "keyring-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)
	
	// Create keyring service with temp dir
	ks := &KeyringService{
		serviceName: "test-service",
		dataDir:     tmpDir,
		cache:       make(map[string]string),
	}
	
	// Test availability
	if !ks.IsAvailable() {
		t.Error("expected keyring to be available")
	}
	
	// Test set and get
	err = ks.Set("test-key", "secret-password")
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	
	password, err := ks.Get("test-key")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if password != "secret-password" {
		t.Errorf("expected 'secret-password', got %q", password)
	}
	
	// Test get from cache
	password, err = ks.Get("test-key")
	if err != nil {
		t.Fatalf("Get from cache failed: %v", err)
	}
	if password != "secret-password" {
		t.Errorf("expected 'secret-password' from cache, got %q", password)
	}
	
	// Test get non-existent
	_, err = ks.Get("nonexistent")
	if err == nil {
		t.Error("expected error for non-existent key")
	}
	
	// Test delete
	err = ks.Delete("test-key")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	
	_, err = ks.Get("test-key")
	if err == nil {
		t.Error("expected error after delete")
	}
}

func TestKeyringService_GenerateKeyringKey(t *testing.T) {
	ks := NewKeyringService()
	
	key := ks.GenerateKeyringKey("conn-123")
	expected := "connection_conn-123_password"
	if key != expected {
		t.Errorf("expected %q, got %q", expected, key)
	}
}

func TestKeyringService_EncryptDecrypt(t *testing.T) {
	key := []byte("test-key")
	plaintext := []byte("secret data")
	
	encrypted, err := encrypt(plaintext, key)
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}
	
	if string(encrypted) == string(plaintext) {
		t.Error("encrypted data should differ from plaintext")
	}
	
	decrypted, err := decrypt(encrypted, key)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}
	
	if string(decrypted) != string(plaintext) {
		t.Errorf("expected %q, got %q", plaintext, decrypted)
	}
}

func TestKeyringService_EncryptDecrypt_WrongKey(t *testing.T) {
	key := []byte("test-key")
	plaintext := []byte("secret data")
	
	encrypted, err := encrypt(plaintext, key)
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}
	
	// Try decrypting with wrong key
	wrongKey := []byte("wrong-key")
	_, err = decrypt(encrypted, wrongKey)
	if err == nil {
		t.Error("expected error decrypting with wrong key")
	}
}

func TestKeyringService_Decrypt_TooShort(t *testing.T) {
	key := []byte("test-key")
	
	// Data too short for nonce
	_, err := decrypt([]byte("short"), key)
	if err == nil {
		t.Error("expected error for too short ciphertext")
	}
}

func TestConfigRepository(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	repo := NewConfigRepository(db)
	
	// Test get non-existent (returns empty string, no error)
	val, err := repo.Get("nonexistent")
	if err != nil {
		t.Fatalf("Get non-existent failed: %v", err)
	}
	if val != "" {
		t.Errorf("expected empty string for non-existent key, got %q", val)
	}
	
	// Test set and get
	err = repo.Set("app.theme", "dark")
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	
	val, err = repo.Get("app.theme")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if val != "dark" {
		t.Errorf("expected 'dark', got %q", val)
	}
	
	// Test overwrite
	err = repo.Set("app.theme", "light")
	if err != nil {
		t.Fatalf("Set overwrite failed: %v", err)
	}
	
	val, err = repo.Get("app.theme")
	if err != nil {
		t.Fatalf("Get after overwrite failed: %v", err)
	}
	if val != "light" {
		t.Errorf("expected 'light' after overwrite, got %q", val)
	}
}

func TestCleanupRepository(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	repo := NewCleanupRepository(db)
	
	// Test storage usage on empty DB
	usage, err := repo.GetStorageUsage()
	if err != nil {
		t.Fatalf("GetStorageUsage failed: %v", err)
	}
	if usage < 0 {
		t.Errorf("expected non-negative usage, got %d", usage)
	}
	
	// Add some data and check usage increases
	err = db.Save("test", "1", map[string]string{"key": "value"})
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	
	usageAfter, err := repo.GetStorageUsage()
	if err != nil {
		t.Fatalf("GetStorageUsage failed: %v", err)
	}
	if usageAfter <= usage {
		t.Error("expected usage to increase after save")
	}
}

func TestSchemaRepository(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	repo := NewSchemaRepository(db)
	
	// Test upsert
	item := &model.SchemaCache{
		ID:           "1",
		ConnectionID: "conn-1",
		TableName:    "users",
		ColumnName:   "email",
		DataType:     "varchar",
	}
	
	err := repo.Upsert(item)
	if err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}
	
	// Test get by connection
	items, err := repo.GetByConnection("conn-1")
	if err != nil {
		t.Fatalf("GetByConnection failed: %v", err)
	}
	if len(items) != 1 {
		t.Errorf("expected 1 item, got %d", len(items))
	}
	
	// Test get table names
	names, err := repo.GetTableNames("conn-1")
	if err != nil {
		t.Fatalf("GetTableNames failed: %v", err)
	}
	if len(names) != 1 || names[0] != "users" {
		t.Errorf("expected ['users'], got %v", names)
	}
	
	// Test delete by connection
	err = repo.DeleteByConnection("conn-1")
	if err != nil {
		t.Fatalf("DeleteByConnection failed: %v", err)
	}
	
	items, err = repo.GetByConnection("conn-1")
	if err != nil {
		t.Fatalf("GetByConnection after delete failed: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("expected 0 items after delete, got %d", len(items))
	}
}

func TestAuditRepository(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	repo := NewAuditRepository(db)
	
	// Test create
	log := &model.AuditLog{
		ID:             "audit-1",
		QuerySessionID: "query-1",
		EventType:      "sql_generated",
		DetailsJSON:    "{}",
	}
	
	err := repo.Create(log)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	
	if log.CreatedAt.IsZero() {
		t.Error("CreatedAt should be set")
	}
	
	// Test list
	logs, err := repo.List(10)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(logs) != 1 {
		t.Errorf("expected 1 log, got %d", len(logs))
	}
}
