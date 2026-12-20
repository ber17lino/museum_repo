import { useCallback, useEffect, useState } from "react";
import { api } from "../api.js";
import Modal from "./Modal.jsx";
import ItemForm from "./ItemForm.jsx";
import ItemCard from "./ItemCard.jsx";

export default function CatalogTab({ storages, storageName, showToast }) {
  const [items, setItems] = useState([]);
  const [query, setQuery] = useState("");
  const [storageId, setStorageId] = useState("0");
  const [archived, setArchived] = useState(false);
  const [editing, setEditing] = useState(null);
  const [cardId, setCardId] = useState(null);

  const loadItems = useCallback(async () => {
    try {
      const response = await api.listItems(query, storageId === "0" ? "" : storageId, archived);
      setItems(response.items || []);
    } catch (error) {
      setItems([]);
      showToast("Ошибка: " + error.message);
    }
  }, [query, storageId, archived, showToast]);

  useEffect(() => {
    const timer = setTimeout(loadItems, 250);
    return () => clearTimeout(timer);
  }, [loadItems]);

  const handleSave = async (item) => {
    try {
      await api.upsertItem(item);
      setEditing(null);
      showToast("Предмет сохранён");
      loadItems();
    } catch (error) {
      showToast("Ошибка: " + error.message);
    }
  };

  const handleArchive = async (id) => {
    try {
      await api.archiveItem(id);
      showToast("Предмет перемещён в архив");
      loadItems();
    } catch (error) {
      showToast("Ошибка: " + error.message);
    }
  };

  return (
    <section className="panel">
      <div className="toolbar">
        <input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Поиск по названию" />
        <select value={storageId} onChange={(event) => setStorageId(event.target.value)}>
          <option value="0">Все места хранения</option>
          {storages.map((storage) => (
            <option key={storage.id} value={storage.id}>
              {storage.name}
            </option>
          ))}
        </select>
        <label className="checkbox">
          <input type="checkbox" checked={archived} onChange={(event) => setArchived(event.target.checked)} />
          Только архив
        </label>
        <button className="secondary" onClick={loadItems}>
          Обновить
        </button>
        <button onClick={() => setEditing({})}>Добавить предмет</button>
      </div>

      {items.length === 0 ? (
        <p className="empty">Предметы не найдены</p>
      ) : (
        <div className="cards">
          {items.map((item) => (
            <div className="card" key={item.id}>
              <h3>{item.name}</h3>
              <div className="meta">Инвентарный номер: {item.id}</div>
              <div className="meta">Местонахождение: {storageName(item.storageId)}</div>
              <div className="meta">Материал: {item.material || "—"}</div>
              <div className="meta">
                {item.archived ? <span className="badge archive">в архиве</span> : <span className="badge">в фонде</span>}
              </div>
              <div className="actions">
                <button className="secondary small" onClick={() => setCardId(item.id)}>
                  Карточка
                </button>
                <button className="secondary small" onClick={() => setEditing(item)}>
                  Изменить
                </button>
                <button className="danger small" onClick={() => handleArchive(item.id)}>
                  В архив
                </button>
              </div>
            </div>
          ))}
        </div>
      )}

      {editing && (
        <Modal onClose={() => setEditing(null)}>
          <ItemForm item={editing.id ? editing : null} storages={storages} onSave={handleSave} />
        </Modal>
      )}

      {cardId && (
        <Modal onClose={() => setCardId(null)}>
          <ItemCard itemId={cardId} storageName={storageName} showToast={showToast} />
        </Modal>
      )}
    </section>
  );
}
