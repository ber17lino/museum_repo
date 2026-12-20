import { useCallback, useEffect, useState } from "react";
import { api } from "../api.js";

const EMPTY = { itemId: "", fromStorageId: "", toStorageId: "", movedAt: "", reason: "" };

export default function MovementsTab({ storages, storageName, showToast }) {
  const [movements, setMovements] = useState([]);
  const [form, setForm] = useState(EMPTY);
  const [currentItem, setCurrentItem] = useState(null);
  const [loadingItem, setLoadingItem] = useState(false);

  const loadMovements = useCallback(async () => {
    try {
      const response = await api.getMovements();
      setMovements(response.movements || []);
    } catch (error) {
      setMovements([]);
      showToast("Ошибка: " + error.message);
    }
  }, [showToast]);

  useEffect(() => {
    loadMovements();
  }, [loadMovements]);

  // Автоматически подтягиваем текущее место хранения предмета по его ID,
  // чтобы не выбирать «Откуда» вручную.
  useEffect(() => {
    const itemId = Number(form.itemId);
    if (!itemId || itemId <= 0) {
      setCurrentItem(null);
      setForm((prev) => (prev.fromStorageId ? { ...prev, fromStorageId: "" } : prev));
      return;
    }

    let active = true;
    setLoadingItem(true);
    api
      .getItemsByIds([itemId])
      .then((response) => {
        if (!active) {
          return;
        }
        const item = (response.items || [])[0] || null;
        setCurrentItem(item);
        setForm((prev) => ({
          ...prev,
          fromStorageId: item && item.storageId ? String(item.storageId) : "",
        }));
      })
      .catch(() => {
        if (active) {
          setCurrentItem(null);
        }
      })
      .finally(() => {
        if (active) {
          setLoadingItem(false);
        }
      });

    return () => {
      active = false;
    };
  }, [form.itemId]);

  const update = (field) => (event) => setForm((prev) => ({ ...prev, [field]: event.target.value }));

  const handleSubmit = async (event) => {
    event.preventDefault();
    if (!form.fromStorageId) {
      showToast("Не удалось определить текущее место хранения предмета");
      return;
    }
    try {
      await api.createMovement(form);
      setForm(EMPTY);
      setCurrentItem(null);
      showToast("Перемещение зарегистрировано");
      loadMovements();
    } catch (error) {
      showToast("Ошибка: " + error.message);
    }
  };

  return (
    <section className="panel">
      <form className="form-grid" onSubmit={handleSubmit}>
        <label>
          Предмет (ID)
          <input type="number" min="1" value={form.itemId} onChange={update("itemId")} required />
        </label>
        <label>
          Откуда (текущее место)
          <input
            type="text"
            value={
              loadingItem
                ? "Загрузка..."
                : currentItem && form.fromStorageId
                ? storageName(form.fromStorageId)
                : "—"
            }
            readOnly
          />
        </label>
        <label>
          Куда
          <select value={form.toStorageId} onChange={update("toStorageId")} required>
            <option value="">Выберите место</option>
            {storages.map((storage) => (
              <option
                key={storage.id}
                value={storage.id}
                disabled={String(storage.id) === form.fromStorageId}
              >
                {storage.name}
              </option>
            ))}
          </select>
        </label>
        <label>
          Дата
          <input type="date" value={form.movedAt} onChange={update("movedAt")} required />
        </label>
        <label className="full">
          Причина
          <input type="text" value={form.reason} onChange={update("reason")} placeholder="Например: выставка" required />
        </label>
        <button type="submit" disabled={!form.fromStorageId}>
          Зарегистрировать перемещение
        </button>
      </form>

      {movements.length === 0 ? (
        <p className="empty">Перемещения не зарегистрированы</p>
      ) : (
        <div className="cards">
          {movements.map((movement) => (
            <div className="card" key={movement.id}>
              <h3>Предмет #{movement.itemId}</h3>
              <div className="meta">
                {storageName(movement.fromStorageId)} → {storageName(movement.toStorageId)}
              </div>
              <div className="meta">Дата: {movement.movedAt}</div>
              <div className="meta">Причина: {movement.reason}</div>
            </div>
          ))}
        </div>
      )}
    </section>
  );
}
