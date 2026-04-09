import { useState } from "react";
import { AdjustStockForm } from "./AdjustStockForm";
import { ImportStockForm } from "./ImportStockForm";
import { StockList } from "./StockList";

type InventoryTab = "stock" | "adjust" | "import";

const tabs: { id: InventoryTab; label: string }[] = [
	{ id: "stock", label: "Tồn kho" },
	{ id: "adjust", label: "Điều chỉnh" },
	{ id: "import", label: "Nhập kho" },
];

export function InventoryPage() {
	const [activeTab, setActiveTab] = useState<InventoryTab>("stock");

	return (
		<div className="page">
			<div className="page__header">
				<h1>Quản lý tồn kho</h1>
			</div>
			<div className="tabs" style={{ marginBottom: "1rem" }}>
				{tabs.map((tab) => (
					<button
						key={tab.id}
						type="button"
						className={`btn ${activeTab === tab.id ? "btn--primary" : "btn--secondary"}`}
						onClick={() => setActiveTab(tab.id)}
					>
						{tab.label}
					</button>
				))}
			</div>
			{activeTab === "stock" ? <StockList /> : null}
			{activeTab === "adjust" ? <AdjustStockForm /> : null}
			{activeTab === "import" ? <ImportStockForm /> : null}
		</div>
	);
}
