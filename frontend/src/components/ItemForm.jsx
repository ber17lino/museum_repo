import { useState } from "react";

const EMPTY = {
  id: "",
  name: "",
  storageId: "",
  archived: false,
  material: "",
  dimensions: "",
  weight: "",
  period: "",
  condition: "",
  additionalInfo: "",
};

export default function ItemForm({ item, storages, onSave }) {
  const [form, setForm] = useState(() => ({
    ...EMPTY,
    ...(item || {}),
    storageId: item?.storageId ?? (storages[0] ? storages[0].id : ""),
  }));

  const update = (field) => (event) => {
    const value = event.target.type === "checkbox" ? event.target.checked : event.target.value;
    setForm((prev) => ({ ...prev, [field]: value }));
  };

  const handleSubmit = (event) => {
    event.preventDefault();
    onSave(form);
  };

  return (
    <form className="form-grid" onSubmit={handleSubmit}>
      <h2>{item ? "Редактирование предмета" : "Новый музейный предмет"}</h2>
      <label>
        Инвентарный номер (ID)
        <input type="number" min="1" value={form.id} onChange={update("id")} readOnly={Boolean(item)} required />
      </label>
      <label>
        Название
        <input type="text" value={form.name} onChange={update("name")} required />
      </label>
      <label>
        Место хранения
        <select value={form.storageId} onChange={update("storageId")}>
          {storages.map((storage) => (
            <option key={storage.id} value={storage.id}>
              {storage.name}
            </option>
          ))}
        </select>
      </label>
      <label>
        Материал
        <input type="text" value={form.material} onChange={update("material")} />
      </label>
      <label>
        Размеры
        <input type="text" value={form.dimensions} onChange={update("dimensions")} />
      </label>
      <label>
        Вес
        <input type="text" value={form.weight} onChange={update("weight")} />
      </label>
      <label>
        Период создания
        <input type="text" value={form.period} onChange={update("period")} />
      </label>
      <label>
        Состояние
        <input type="text" value={form.condition} onChange={update("condition")} />
      </label>
      <label className="full">
        Дополнительная информация
        <input type="text" value={form.additionalInfo} onChange={update("additionalInfo")} />
      </label>
      <label className="checkbox">
        <input type="checkbox" checked={form.archived} onChange={update("archived")} />
        Архивировать
      </label>
      <button type="submit">Сохранить</button>
    </form>
  );
}
