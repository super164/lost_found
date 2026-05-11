<template>
  <div style="display:flex;gap:8px;align-items:center">
    <el-input :placeholder="placeholder" :model-value="modelValue" @input="$emit('update:modelValue', $event)" style="width:300px" />
    <el-button type="primary" @click="$emit('search', modelValue)">搜索</el-button>
  </div>
</template>

<script>
export default {
  props: {
    modelValue: { type: String, default: '' },
    placeholder: { type: String, default: '输入关键词' }
  },
  emits: ['update:modelValue', 'search']
}
</script>
