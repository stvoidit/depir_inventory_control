<template>
    <el-upload
        :show-file-list="false"
        :on-change="onChange"
        :auto-upload="false"
        accept="image/png,image/jpeg"
        :disabled="isDisabled">
        <div
            v-if="isDisabled"
            class="el-upload-list el-upload-list--picture-card">
            <div
                class="el-upload-list__item is-ready">
                <div>
                    <el-image
                        v-if="imageData.length"
                        lazy
                        :src="imageData"
                        :alt="altName" />
                    <span class="el-upload-list__item-actions">
                        <!--HACK: ВАЖНО! необходимо именно @click.stop.prevent
                        иначе после "удаления" файла ивент пойдет выше и вызовет выбор файла для юзера -->
                        <span
                            class="el-upload-list__item-delete"
                            @click.stop.prevent="handleRemove">
                            <el-icon><delete /></el-icon>
                        </span>
                    </span>
                </div>
            </div>
        </div>
        <el-icon v-else>
            <plus />
        </el-icon>
    </el-upload>
</template>
<script setup lang="ts">
import { computed } from "vue";
import type { UploadFile } from "element-plus";
const props = defineProps({
    imageData: { type: String, default: "" },
    altName: { type: String, default: "" }
});
const emit = defineEmits(["encoded"]);
const reader = new FileReader();
reader.onloadend = () => {
    if (typeof reader.result === "string") {
        emit("encoded", reader.result);
    }
};
const onChange = (uploadFile: UploadFile) => {
    if (!uploadFile.raw) return;
    reader.readAsDataURL(uploadFile.raw);
};
const handleRemove = () => emit("encoded", "");
const isDisabled = computed(() => props.imageData.length > 0);
</script>

<style>
.el-upload-list--picture-card {
    --el-upload-list-picture-card-size: none;
}
.el-upload-list--picture-card .el-upload-list__item {
    margin: 0;
    border: none;
    border-radius: 0;
}
</style>
