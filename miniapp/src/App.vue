<script>
export default {};
</script>
<style>
page {
  background: #f4f5ef;
  color: #192923;
  font-family: "PingFang SC", sans-serif;
  font-size: 30rpx;
}
.page {
  padding: 30rpx 26rpx 80rpx;
}
.head,
.card {
  border-radius: 22rpx;
  padding: 30rpx;
  margin-bottom: 24rpx;
}
.head {
  background: #15362f;
  color: white;
}
.head .subtle {
  color: #c0d4c5;
}
.head .name {
  font-size: 50rpx;
}
.name,
.title {
  font-weight: 700;
  display: block;
  margin: 8rpx 0 16rpx;
}
.title {
  font-size: 36rpx;
}
.card {
  background: white;
  border: 1px solid #dce3d7;
}
.card.flush {
  padding: 0;
  overflow: hidden;
}
.pad {
  padding: 24rpx;
}
.subtle,
.small {
  display: block;
  color: #617269;
  font-size: 25rpx;
  line-height: 1.7;
}
.hero {
  width: 100%;
  height: 325rpx;
  display: block;
  background: #e2e6dd;
}
.price {
  font-size: 44rpx;
  font-weight: 700;
  color: #225340;
}
.row,
.actions {
  display: flex;
  align-items: center;
  gap: 14rpx;
  flex-wrap: wrap;
}
.row {
  justify-content: space-between;
}
.actions {
  margin: 16rpx 0;
}
.actions button {
  margin: 0;
}
.btn,
.light {
  font-size: 29rpx;
  line-height: 1.4;
  padding: 19rpx 28rpx;
  border-radius: 14rpx;
}
.btn {
  background: #183c33;
  color: white;
}
.light {
  background: #e9eee6;
  color: #223d31;
}
.head .light {
  background: #c9e8a5;
}
.btn::after,
.light::after {
  border: 0;
}
.badge {
  display: inline-block;
  background: #e2efda;
  color: #35593c;
  padding: 5rpx 15rpx;
  font-size: 23rpx;
  border-radius: 40rpx;
}
.field {
  display: block;
  margin: 20rpx 0;
}
.field input,
.field textarea,
.pick {
  background: #f7f8f4;
  border: 1px solid #d7dfd3;
  border-radius: 12rpx;
  margin-top: 8rpx;
  padding: 16rpx 18rpx;
  font-size: 29rpx;
}
.field textarea {
  width: auto;
  min-height: 100rpx;
}
.warn {
  color: #963b29;
  background: #fff1ec;
  padding: 16rpx;
  border-radius: 10rpx;
  margin: 16rpx 0;
}
.empty {
  color: #68746d;
  text-align: center;
  padding: 35rpx;
}
.line {
  border-bottom: 1px solid #e0e6dc;
  padding: 18rpx 0;
}
.thumb {
  width: 150rpx;
  height: 100rpx;
}
.space {
  margin: 18rpx 0;
}
button[disabled] {
  opacity: 0.55;
}
</style>
