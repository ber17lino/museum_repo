import { useCallback, useEffect, useState } from "react";
import { api } from "./api.js";
import CatalogTab from "./components/CatalogTab.jsx";
import StoragesTab from "./components/StoragesTab.jsx";
import MovementsTab from "./components/MovementsTab.jsx";
import Toast from "./components/Toast.jsx";

const TABS = [
  { id: "catalog", label: "Каталог" },
  { id: "storages", label: "Места хранения" },
  { id: "movements", label: "Перемещения" },
];

export default function App() {
  const [tab, setTab] = useState("catalog");
  const [storages, setStorages] = useState([]);
  const [toast, setToast] = useState("");

  const showToast = useCallback((message) => {
    setToast(message);
    setTimeout(() => setToast(""), 3000);
  }, []);

  const refreshStorages = useCallback(async () => {
    try {
      const response = await api.getStorages();
      setStorages(response.storages || []);
    } catch (error) {
      setStorages([]);
      showToast("Ошибка: " + error.message);
    }
  }, [showToast]);

  useEffect(() => {
    refreshStorages();
  }, [refreshStorages]);

  const storageName = useCallback(
    (id) => {
      const storage = storages.find((item) => String(item.id) === String(id));
      return storage ? storage.name : "не задано";
    },
    [storages]
  );

  return (
    <div className="app">
      <header className="app-header">
        <div className="brand">
          <h1>Музейный фонд</h1>
          <p className="subtitle">Каталог предметов, электронные паспорта и учёт перемещений</p>
        </div>
        <nav className="tabs">
          {TABS.map((item) => (
            <button
              key={item.id}
              className={tab === item.id ? "tab active" : "tab"}
              onClick={() => setTab(item.id)}
            >
              {item.label}
            </button>
          ))}
        </nav>
      </header>

      <main>
        {tab === "catalog" && (
          <CatalogTab storages={storages} storageName={storageName} showToast={showToast} />
        )}
        {tab === "storages" && (
          <StoragesTab storages={storages} refreshStorages={refreshStorages} showToast={showToast} />
        )}
        {tab === "movements" && (
          <MovementsTab storages={storages} storageName={storageName} showToast={showToast} />
        )}
      </main>

      <Toast message={toast} />
    </div>
  );
}
