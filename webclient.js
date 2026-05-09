const ws = new WebSocket(
  "ws://localhost:8090/ws?device_id=device1&user_id=user1",
);

ws.onopen = () => {
  // Send location update
  ws.send(
    JSON.stringify({
      device_id: "device1",
      user_id: "user1",
      latitude: 47.6126833,
      longitude: -122.289167,
    }),
  );
};

ws.onmessage = (event) => {
  console.log("Location update:", JSON.parse(event.data));
};
