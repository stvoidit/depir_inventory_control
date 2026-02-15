<template>
    <div>
        <div class="container">
            <div class="block">
                <h2 class="stepTitle">
                    Шаг 1. Создание заявки
                </h2>
                <p class="textInstruction firstText">
                    Создать заявку на канцтовары можно двумя способами: <br />1. На
                    главной странице модуля нажать кнопку
                    <span class="colorWord">«Создать заявку»</span>; <br />2. Нажать на
                    <span class="colorWord">эмблему модуля</span> с любой страницы модуля.
                </p>
                <img
                    src="/1.jpg"
                    class="firstImg" />
            </div>
            <div class="block">
                <h2 class="stepTitle">
                    Шаг 2. Заполнение карточки заявки
                </h2>
                <p class="textInstruction secondText">
                    В всплывающем окне:
                </p>
                <img
                    src="/2.jpg"
                    class="secondImg" />
                <p class="textInstruction fourthText">
                    1. Проверьте <span class="colorWord">контактные данные</span>;
                    <br />2. Добавьте интересующие позиции из каталога; <br />3. При желании, оставьте комментарий по заявке в
                    блоке
                    <span class="colorWord">«Комментарий заказчика».</span>
                </p>
            </div>
            <div class="block">
                <h2 class="stepTitle">
                    Шаг 3. Отправка заявки
                </h2>
                <p class="textInstruction thirdText">
                    Когда заполнение заявки завершено, её можно
                    <span class="colorWord">«Отправить»</span> на обработку или
                    <span class="colorWord">«Сохранить»</span> в качестве черновика.
                </p>
                <img
                    src="/3.jpg"
                    class="thirdImg" />
                <p class="textInstruction fifthText">
                    <span class="colorWord">Внимание!!!</span> Редактировать можно только
                    черновик заявки. После отправки на обработку изменить заявку нельзя.
                </p>
            </div>
        </div>
    </div>
</template>

<style scoped>
.container {
  display: flex;
  align-items: baseline;
  justify-content: space-evenly;
}

.block {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  width: 31%;
}

.stepTitle {
  text-align: left;
  color: #aa001d;
}

.firstImg,
.secondImg,
.thirdImg {
  width: 90%;
}

/* .secondImg {
  width: 500px;
  height: 460px;
} */

.textInstruction {
  width: 90%;
  font-size: 0.95em;
}

.firstText,
.secondText,
.thirdText {
  margin: 1% 0% 1% 0%;
}

.fourthText {
  width: 90%;
}

.fifthText {
  margin-top: 1%;
}

.colorWord {
  color: #aa001d;
}
</style>
