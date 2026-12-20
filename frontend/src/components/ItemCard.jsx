import { useEffect, useState } from "react";
import { api } from "../api.js";

export default function ItemCard({ itemId, storageName, showToast }) {
  const [item, setItem] = useState(null);
  const [history, setHistory] = useState([]);

  useEffect(() => {
    let active = true;

    async function load() {
      try {
        const itemResponse = await api.getItemsByIds([itemId]);
        const movementResponse = await api.getMovementsByItem(itemId);
        if (!active) {
          return;
        }
        setItem((itemResponse.items || [])[0] || null);
        setHistory(movementResponse.movements || []);
      } catch (error) {
        showToast("Ошибка: " + error.message);
      }
    }

    load();
    return () => {
      active = false;
    };
  }, [itemId, showToast]);

  if (!item) {
    return <p className="empty">Загрузка...</p>;
  }

  return (
    <>
      <h2>{item.name}</h2>
      <div className="meta">Инвентарный номер: {item.id}</div>
      <div className="meta">
        {item.archived ? <span className="badge archive">в архиве</span> : <span className="badge">в фонде</span>}
      </div>
      <dl className="passport">
        <dt>Текущее местонахождение</dt>
        <dd>{storageName(item.storageId)}</dd>
        <dt>Материал</dt>
        <dd>{item.material || "—"}</dd>
        <dt>Размеры</dt>
        <dd>{item.dimensions || "—"}</dd>
        <dt>Вес</dt>
        <dd>{item.weight || "—"}</dd>
        <dt>Период создания</dt>
        <dd>{item.period || "—"}</dd>
        <dt>Состояние</dt>
        <dd>{item.condition || "—"}</dd>
        <dt>Дополнительно</dt>
        <dd>{item.additionalInfo || "—"}</dd>
      </dl>
      <h3>История перемещений</h3>
      {history.length === 0 ? (
        <p className="empty">Перемещений не зарегистрировано</p>
      ) : (
        <ul className="history">
          {history.map((movement) => (
            <li key={movement.id}>
              {movement.movedAt}: {storageName(movement.fromStorageId)} → {storageName(movement.toStorageId)} ({movement.reason})
            </li>
          ))}
        </ul>
      )}
    </>
  );
}
