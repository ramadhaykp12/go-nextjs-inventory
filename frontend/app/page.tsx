"use client";
import { useEffect, useState } from "react";

export default function Home() {
  const [barang, setBarang] = useState([]);
  const [formData, setFormData] = useState({ nama: "", stok: 0, harga: 0 });

  // Fungsi untuk mengambil data dari backend
  const fetchBarang = async () => {
    try {
      const res = await fetch("http://localhost:8080/barang");
      const data = await res.json();
      setBarang(data || []);
    } catch (error) {
      console.error("Gagal mengambil data:", error);
    }
  };

  useEffect(() => {
    fetchBarang();
  }, []);

  // Fungsi untuk mengirim data baru ke backend
  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await fetch("http://localhost:8080/barang", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          nama: formData.nama,
          stok: parseInt(formData.stok.toString()),
          harga: parseFloat(formData.harga.toString()),
        }),
      });
      // Reset form dan refresh data
      setFormData({ nama: "", stok: 0, harga: 0 });
      fetchBarang();
    } catch (error) {
      console.error("Gagal menambah barang:", error);
    }
  };

  // Fungsi delete di Next.js
const deleteBarang = async (id: number) => {
  const targetId = Number(id);
  if (!Number.isFinite(targetId) || targetId <= 0) return;

  if (confirm("Yakin ingin menghapus?")) {
    await fetch(`http://localhost:8080/barang/${encodeURIComponent(String(targetId))}`, {
      method: "DELETE",
    });
    fetchBarang(); // Refresh data setelah hapus
  }
};

const updateBarang = async (id: number) => {
  const targetId = Number(id);
  if (!Number.isFinite(targetId) || targetId <= 0) return;

  const nama = prompt("Masukkan nama baru:");
  const stok = prompt("Masukkan stok baru:");
  const harga = prompt("Masukkan harga baru:");

  if (nama && stok && harga) {
    await fetch(`http://localhost:8080/barang/${encodeURIComponent(String(targetId))}`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        nama,
        stok: parseInt(stok, 10),
        harga: parseFloat(harga),
      }),
    });
    fetchBarang(); // Refresh data setelah update
  }
}

  return (
    <main className="p-10">
      <h1 className="text-2xl font-bold mb-5">Dashboard Inventaris</h1>

      {/* Form Tambah Barang */}
      <form onSubmit={handleSubmit} className="mb-10 p-4 border rounded-lg bg-gray-50 flex gap-4 items-end">
        <div>
          <label className="block text-sm font-medium">Nama Barang</label>
          <input
            className="border p-2 rounded w-full"
            value={formData.nama}
            onChange={(e) => setFormData({ ...formData, nama: e.target.value })}
            required
          />
        </div>
        <div>
          <label className="block text-sm font-medium">Stok</label>
          <input
            type="number"
            className="border p-2 rounded w-full"
            value={formData.stok}
            onChange={(e) => setFormData({ ...formData, stok: parseInt(e.target.value) })}
            required
          />
        </div>
        <div>
          <label className="block text-sm font-medium">Harga</label>
          <input
            type="number"
            className="border p-2 rounded w-full"
            value={formData.harga}
            onChange={(e) => setFormData({ ...formData, harga: parseFloat(e.target.value) })}
            required
          />
        </div>
        <button type="submit" className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700">
          Tambah
        </button>
      </form>

      {/* Tabel Data Barang */}
      <table className="w-full border">
        <thead>
          <tr className="bg-gray-200">
            <th className="p-2">ID</th>
            <th className="p-2">Nama</th>
            <th className="p-2">Stok</th>
            <th className="p-2">Harga</th>
          </tr>
        </thead>
        <tbody>
          {barang.map((b: any) => (
  <tr key={b.id} className="border-t text-center">
    <td className="p-2">{b.id}</td>
    <td className="p-2">{b.nama}</td>
    <td className="p-2">{b.stok}</td>
    <td className="p-2">Rp{b.harga.toLocaleString()}</td>
    <td className="p-2">
      <button 
        onClick={() => deleteBarang(b.id)} 
        className="bg-red-500 text-white px-2 py-1 rounded"
      >
        Hapus
      </button>
    </td>
    <td className="p-2">
      <button 
        onClick={() => updateBarang(b.id)} 
        className="bg-blue-500 text-white px-2 py-1 rounded"
      >
        Edit
      </button>
    </td>
  </tr>
))}
        </tbody>
      </table>
    </main>
  );
}