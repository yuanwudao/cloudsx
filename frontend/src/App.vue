<template>
    <router-view></router-view>
</template>

<style>
* {
    margin: 0;
    padding: 0;
    list-style-type: none;
}
a,img,div {
    border: 0;
    outline: none;
    text-decoration: none;
}
html,body {
    background-color: #EFF3F6;
    font-family: "Microsoft Yahei";
    color: #303133;
    z-index: 1;
    height: 100%;
}
h1,h2,h3,h4,h5,h6,button,input,select,textarea {
    font-size: 100%;
}
.clear {
    clear: both;
}

[v-cloak] {
    display: none;
}

.avatar-uploader .el-upload {
    border: 1px dashed #d9d9d9;
    border-radius: 6px;
    cursor: pointer;
    position: relative;
    overflow: hidden;
}
.avatar-uploader .el-upload:hover {
    border-color: #409EFF;
}
.avatar-uploader-icon {
    font-size: 28px;
    color: #8c939d;
    width: 80px;
    height: 80px;
    line-height: 80px !important;
    text-align: center;
}
.avatar {
    width: 80px;
    height: 80px;
    display: block;
}
body > div[style*="position: absolute; top: -50000px; width: 50000px"] {
    width: 1px !important;
    height: 1px !important;
    overflow: hidden !important;
}
</style>