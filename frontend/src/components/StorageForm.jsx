import { useState } from "react";

export default function StorageForm({ storage, onSave }) {
  const [name, setName] = useState(storage.name);
  const [description, setDescription] = useState(storage.description);

  const handleSubmit = (event) => {
    event.preventDefault();
    onSave(storage, { name, description });
  };

  return (
    <form className="form-grid" onSubmit={handleSubmit}>
      <h2>Место хранения</h2>
      <label>
        Название
        <input type="text" value={name} onChange={(event) => setName(event.target.value)} required />
      </label>
      <label className="full">
        Описание
        <input type="text" value={description} onChange={(event) => setDescription(event.target.value)} />
      </label>
      <button type="submit">Сохранить</button>
    </form>
  );
}
