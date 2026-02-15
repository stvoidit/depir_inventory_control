<template>
    <div class="containerHome">
        <div class="textOnHomePage">
            <h2>Канцелярская продукция</h2>
            <h4>Оставьте свою заявку на канцелярскую продукцию</h4>
            <div class="instructionAndRequest">
                <el-button
                    id="instructionButton"
                    class="instruction"
                    type="primary"
                    plain
                    @click="handleClick">
                    Инструкция
                </el-button>
                <el-button
                    id="createRequestButton"
                    class="instruction"
                    type="success"
                    plain
                    @click="emitOpenDialog">
                    Cоздать заявку
                </el-button>
            </div>
        </div>
        <div class="imgOnHomePage">
            <img
                src="/homepage.jpg"
                class="homepageImg" />
        </div>
        <router-view />
    </div>
</template>

<script setup lang="ts">
import { useRouter } from "vue-router";
const emit = defineEmits(["openDialog"]);
const router = useRouter();
const handleClick = () => router.push("/instruction");
const emitOpenDialog = () => emit("openDialog", true);
</script>

<style scoped>
.containerHome {
  display: flex;
  justify-content: space-between;
  padding: 10% 3% 0% 3%;
}
h2 {
  font-size: 48px;
  margin: 1rem;
}

h4 {
  font-size: 24px;
  margin-bottom: 3rem;
}

.textOnHomePage {
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 65%;
}

.homepageImg {
  width: 100%;
}

.instructionAndRequest {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 27%;
}

.instruction {
  margin-top: 1%;
  cursor: pointer;
  text-align: center;
  min-width: 128px;
  max-height: 31px;
}
</style>
