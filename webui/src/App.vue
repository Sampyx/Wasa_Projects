<script setup>
import {RouterView, getCurrentInstance} from 'vue';
const { appContext } = getCurrentInstance();
const globalError = appContext.config.globalProperties.$globalError;
</script>
<template>
  <div>
    <ErrorMsg v-if="globalError && globalError.message" :msg="globalError.message" />
    <RouterView />
  </div>
</template>
<style>	

body {
	margin: 0;
	font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
}
</style>