"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import toast from "react-hot-toast";

interface Item {
  ID: number;
  Name: string;
  Price: number;
}

export default function ItemsPage() {
  const router = useRouter();
  const [items, setItems] = useState<Item[]>([]);

  useEffect(() => {
    const token = localStorage.getItem("token");
    if (!token) {
      router.push("/login");
      return;
    }
    fetch("http://localhost:8080/items")
      .then((res) => res.json())
      .then(setItems);
  }, []);

  const addToCart = async (id: number) => {
    const token = localStorage.getItem("token");
    await fetch("http://localhost:8080/carts", {
      method: "POST",
      headers: { "Content-Type": "application/json", Authorization: token || "" },
      body: JSON.stringify({ itemID: id }),
    });
    toast.success("Item added to cart!");
  };

  const checkout = async () => {
    const token = localStorage.getItem("token");
    const res = await fetch("http://localhost:8080/orders", {
      method: "POST",
      headers: { Authorization: token || "" },
    });
    if (res.ok) toast.success("Order successful!");
  };

  const showCart = async () => {
    const token = localStorage.getItem("token");
    const res = await fetch("http://localhost:8080/carts", {
      headers: { Authorization: token || "" },
    });
    const data = await res.json();
    toast(JSON.stringify(data));
  };

  const showOrders = async () => {
    const token = localStorage.getItem("token");
    const res = await fetch("http://localhost:8080/orders", {
      headers: { Authorization: token || "" },
    });
    const data = await res.json();
    toast(JSON.stringify(data));
  };

  return (
    <div className="p-8">
      <div className="flex gap-4 mb-6">
        <button
          onClick={checkout}
          className="bg-green-600 text-white px-4 py-2 rounded-lg"
        >
          Checkout
        </button>
        <button
          onClick={showCart}
          className="bg-yellow-400 px-4 py-2 rounded-lg"
        >
          Cart
        </button>
        <button
          onClick={showOrders}
          className="bg-blue-500 text-white px-4 py-2 rounded-lg"
        >
          Order History
        </button>
      </div>
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        {items.map((item) => (
          <div
            key={item.ID}
            onClick={() => addToCart(item.ID)}
            className="border p-4 rounded-xl cursor-pointer hover:shadow"
          >
            <h2 className="font-bold text-lg">{item.Name}</h2>
            <p>₹{item.Price}</p>
          </div>
        ))}
      </div>
    </div>
  );
}
