import { BrowserRouter, Route, Routes } from "react-router-dom";

function Home() {
	return (
		<div style={{ padding: "2rem", fontFamily: "system-ui" }}>
			<h1>Hasu POS</h1>
			<p>MVP Point of Sale System</p>
			<p>Status: Shell ready</p>
		</div>
	);
}

function App() {
	return (
		<BrowserRouter>
			<Routes>
				<Route path="/" element={<Home />} />
			</Routes>
		</BrowserRouter>
	);
}

export default App;
