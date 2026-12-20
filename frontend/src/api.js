const CATALOG_API = "/catalog";
const MOVEMENT_API = "/movement";

async function request(baseUrl, path, options) {
  const response = await fetch(baseUrl + path, {
    headers: { "Content-Type": "application/json" },
    ...options,
  });

  if (!response.ok) {
    const text = await response.text();
    throw new Error(text || "Ошибка запроса");
  }

  if (response.status === 204) {
    return null;
  }

  const text = await response.text();
  return text ? JSON.parse(text) : null;
}

export const api = {
  listItems(query, storageId, archived) {
    const params = new URLSearchParams();
    if (query) {
      params.set("query", query);
    }
    if (storageId) {
      params.set("storage_id", storageId);
    }
    params.set("archived", archived ? "true" : "false");
    return request(CATALOG_API, "/items?" + params.toString());
  },

  getItemsByIds(ids) {
    return request(CATALOG_API, "/items/get-by-ids", {
      method: "POST",
      body: JSON.stringify({ ids }),
    });
  },

  upsertItem(item) {
    return request(CATALOG_API, "/items/upsert", {
      method: "POST",
      body: JSON.stringify({ items: [item] }),
    });
  },

  archiveItem(id) {
    return request(CATALOG_API, "/items/archive", {
      method: "POST",
      body: JSON.stringify({ id }),
    });
  },

  getStorages() {
    return request(MOVEMENT_API, "/storages");
  },

  createStorage(name, description) {
    return request(MOVEMENT_API, "/storages", {
      method: "POST",
      body: JSON.stringify({ name, description }),
    });
  },

  updateStorage(id, name, description) {
    return request(MOVEMENT_API, "/storages/update", {
      method: "POST",
      body: JSON.stringify({ id, name, description }),
    });
  },

  getMovements() {
    return request(MOVEMENT_API, "/movements");
  },

  getMovementsByItem(itemId) {
    return request(MOVEMENT_API, "/movements/by-item?item_id=" + encodeURIComponent(itemId));
  },

  createMovement(movement) {
    return request(MOVEMENT_API, "/movements", {
      method: "POST",
      body: JSON.stringify(movement),
    });
  },
};
