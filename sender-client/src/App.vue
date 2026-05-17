<template>
  <div class="container">
    <h1>📡 Offline Commander</h1>
    <div class="status-bar" :class="isOnline ? 'online' : 'offline'">
      {{ isOnline ? '🟢 Online' : '🔴 Offline' }}
    </div>
    
    <div class="controls">
      <input v-model="action" placeholder="Action (e.g., create_order)" />
      <input v-model="payloadStr" placeholder='Payload JSON (e.g., {"id": 1})' />
      <button @click="sendCommand" :disabled="!action">Отправить команду</button>
    </div>

    <div class="queue-info">
      <h3>Очередь локально: {{ queueLength }}</h3>
      <ul>
        <li v-for="item in pendingItems" :key="item.id">
          {{ item.action }} <small>(ID: {{ item.id }})</small>
        </li>
      </ul>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue';
import { addToQueue, getAllPending, markAsSynced, clearSynced } from './db';
import axios from 'axios';

// ВАЖНО: Замените IP на актуальный, если изменится
const API_URL = 'http://192.168.0.4:8080/api/commands'; 

const action = ref('');
const payloadStr = ref('');
const isOnline = navigator.onLine;
const queueLength = ref(0);
const pendingItems = ref([]);

const updateQueueUI = async () => {
  const items = await getAllPending();
  pendingItems.value = items;
  queueLength.value = items.length;
};

const syncQueue = async () => {
  if (!navigator.onLine) return;
  
  const items = await getAllPending();
  for (const item of items) {
    try {
      await axios.post(API_URL, {
        action: item.action,
        payload: typeof item.payload === 'string' ? JSON.parse(item.payload) : item.payload
      });
      await markAsSynced(item.id);
      console.log(`Synced item ${item.id}`);
    } catch (e) {
      console.error(`Failed to sync ${item.id}`, e);
      break; 
    }
  }
  await clearSynced();
  await updateQueueUI();
};

const sendCommand = async () => {
  let payloadObj = {};
  try {
    payloadObj = payloadStr.value ? JSON.parse(payloadStr.value) : {};
  } catch (e) {
    alert('Invalid JSON in payload');
    return;
  }

  const command = { action: action.value, payload: payloadObj };

  if (navigator.onLine) {
    try {
      await axios.post(API_URL, command);
      alert('Отправлено напрямую!');
    } catch (e) {
      await addToQueue(command);
      alert('Ошибка сети, добавлено в очередь');
    }
  } else {
    await addToQueue(command);
    alert('Нет сети, добавлено в очередь');
  }
  
  action.value = '';
  payloadStr.value = '';
  await updateQueueUI();
};

window.addEventListener('online', async () => {
  isOnline.value = true;
  await syncQueue();
});

window.addEventListener('offline', () => {
  isOnline.value = false;
});

onMounted(() => {
  updateQueueUI();
  if (navigator.onLine) syncQueue();
});
</script>

<style>
body { font-family: sans-serif; background: #f0f2f5; padding: 20px; }
.container { max-width: 500px; margin: 0 auto; background: white; padding: 20px; border-radius: 10px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
.status-bar { padding: 10px; text-align: center; border-radius: 5px; margin-bottom: 20px; font-weight: bold; color: white; }
.online { background-color: #4caf50; }
.offline { background-color: #f44336; }
.controls { display: flex; flex-direction: column; gap: 10px; }
input { padding: 10px; border: 1px solid #ddd; border-radius: 5px; }
button { padding: 10px; background: #2196f3; color: white; border: none; border-radius: 5px; cursor: pointer; }
button:disabled { background: #ccc; }
.queue-info { margin-top: 20px; border-top: 1px solid #eee; pt: 10px; }
ul { list-style: none; padding: 0; }
li { padding: 5px 0; border-bottom: 1px solid #f9f9f9; }
</style>
