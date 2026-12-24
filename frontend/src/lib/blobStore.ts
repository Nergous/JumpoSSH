// Files the page keeps for itself (background pictures): too large for localStorage, so in IndexedDB.

const DB = 'jumpossh'
const STORE = 'files'

function run<T>(mode: IDBTransactionMode, use: (store: IDBObjectStore) => IDBRequest<T>): Promise<T> {
  return new Promise((resolve, reject) => {
    const open = indexedDB.open(DB, 1)
    open.onupgradeneeded = () => open.result.createObjectStore(STORE)
    open.onerror = () => reject(open.error)
    open.onsuccess = () => {
      const db = open.result
      const tx = db.transaction(STORE, mode)
      const request = use(tx.objectStore(STORE))
      tx.oncomplete = () => (db.close(), resolve(request.result))
      tx.onabort = tx.onerror = () => (db.close(), reject(tx.error ?? request.error))
    }
  })
}

export async function putBlob(key: string, blob: Blob): Promise<void> {
  await run('readwrite', (s) => s.put(blob, key))
}

/** Null when there is none. */
export async function getBlob(key: string): Promise<Blob | null> {
  const found: unknown = await run('readonly', (s) => s.get(key))
  return found instanceof Blob ? found : null
}

export async function deleteBlob(key: string): Promise<void> {
  await run('readwrite', (s) => s.delete(key))
}
