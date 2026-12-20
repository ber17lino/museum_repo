import { useState } from "react";
import { api } from "../api.js";
import Modal from "./Modal.jsx";
import StorageForm from "./StorageForm.jsx";

export default function StoragesTab({ storages, refreshStorages, showToast }) {
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [editing, setEditing] = useState(null);

  const handleCreate = async (event) => {
    event.preventDefault();
    try {
      await api.createStorage(name, description);
      setName("");
      setDescription("");
      showToast("Место хранения добавлено");
      refreshStorages();
    } catch (error) {
      showToast("Ошибка: " + error.message);
    }
  };

  const handleUpdate = async (storage, values) => {
    try {
      await api.updateStorage(storage.id, values.name, values.description);
      setEditing(null);
      showToast("Место хранения обновлено");
      refreshStorages();
    } catch (error) {
      showToast("Ошибка: " + error.message);
    }
  };

  return (
    <section className="panel">
      <form className="form-inline" onSubmit={handleCreate}>
        <input value={name} onChange={(event) => setName(event.target.value)} placeholder="Название места хранения" required />
        <input value={description} onChange={(event) => setDescription(event.target.value)} placeholder="Описание" />
        <button type="submit">Добавить место</button>
      </form>

      {storages.length === 0 ? (
        <p className="empty">Места хранения ещё не добавлены</p>
      ) : (
        <div className="cards">
          {storages.map((storage) => (
            <div className="card" key={storage.id}>
              <h3>{storage.name}</h3>
              <div className="meta">ID: {storage.id}</div>
              <div className="meta">{storage.description || "без описания"}</div>
              <div className="actions">
                <button className="secondary small" onClick={() => setEditing(storage)}>
                  Изменить
                </button>
              </div>
            </div>
          ))}
        </div>
      )}

      {editing && (
        <Modal onClose={() => setEditing(null)}>
          <StorageForm storage={editing} onSave={handleUpdate} />
        </Modal>
      )}
    </section>
  );
}
