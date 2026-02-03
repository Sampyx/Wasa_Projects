<script>
export default {
	props: {
		msg: {
			type: String
		}
	}
}
</script>

<template>
  <div class="alert alert-danger" role="alert">
    {{ msg }}
  </div>
</template>

<style>
</style>
