<template>
  <div class="container">
    <h1>👁️ Монитор запросов</h1>
    <button @click="fetchData" :disabled="loading">
      {{ loading ? 'Загрузка...' : 'Обновить' }}
    </button>
    
    <div v-if="error" class="error">{{ error }}</div>

    <table v-if="commands.length">
      <thead>
        <tr>
          <th>ID</th>
          <th>Action</th>
          <th>Payload</th>
          <th>IP Отправителя</th>
          <th>Время</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="cmd in commands" :key="cmd.id">
          <td>{{ cmd.id }}</td>
          <td>{{ cmd.action }}</td>
          <td><pre>{{ JSON.stringify(cmd.payload, null, 2) }}</pre></td>
          <td>{{ cmd.source_ip }}</td>
          <td>{{ new Date(cmd.created_at).toLocaleTimeString() }}</td>
        </tr>
      </tbody>
    </table>
    <div v-else>Пока нет команд в БД</div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import axios from 'axios';

// ВАЖНО: Замените IP на актуальный, если изменится
const API_URL = 'http://192.168.0.4:8080/api/commands';
const commands = ref([]);
const loading = ref(false);
const error = ref('');

const fetchData = async () => {
  loading.value = true;
  error.value = '';
  try {
    const res = await axios.get(API_URL);
    commands.value = res.data;
  } catch (e) {
    error.value = 'Не удалось подключиться к серверу: ' + e.message;
  } finally {
    loading.value = false;
  }
};

onMounted(fetchData);
setInterval(fetchData, 5000);
</script>

<style>
body { font-family: sans-serif; background: #eef; padding: 20px; }
.container { max-width: 800px; margin: 0 auto; background: white; padding: 20px; border-radius: 10px; }
table { width: 100%; border-collapse: collapse; margin-top: 20px; }
th, td { border: 1px solid #ddd; padding: 8px; text-align: left; }
th { background-color: #f2f2f2; }
pre { margin: 0; font-size: 0.8em; background: #f9f9f9; padding: 5px; }
button { padding: 10px 20px; background: #673ab7; color: white; border: none; border-radius: 5px; cursor: pointer; }
.error { color: red; margin-top: 10px; }
</style>
