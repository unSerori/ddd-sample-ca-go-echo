local eq = std.assertEqual;

local mergePatchExt = import './mergePatchExt.libsonnet';

// テストケースを記述
[
  // 標準互換

  // 規定値でstd.mergePatchと同じ出力かどうか
  eq(
    mergePatchExt({scalar: 1, array: [0], object: {key: 1}}, {scalar: 1, array: [1, 2], object: {key: 2}}),
    std.mergePatch({scalar: 1, array: [0], object: {key: 1}}, {scalar: 1, array: [1, 2], object: {key: 2}})
  ),

  // 規定値で配列が上書きされるか
  eq(
    mergePatchExt({array: [1]}, {array: [2]}),
    {array: [2]}
  ),

  // 異なる型: 1スカラを配列で上書き、2スカラをオブジェクトで上書き、3配列をスカラで上書き、4配列をオブジェクトで上書き、5オブジェクトをスカラで上書き、6オブジェクトを配列で上書き
  eq(
    mergePatchExt({key1: 1, key2: 1, key3: [1], key4: [1], key5: {k: "v"}, key6: {k: "v"}}, {key1: [1], key2: {k: "v"}, key3: 1, key4: {k: "v"}, key5: 1, key6: [1]}),
    {key1: [1], key2: {k: "v"}, key3: 1, key4: {k: "v"}, key5: 1, key6: [1]},
  ),

  // concatPathsの挙動

  // 全配列の結合を指定した時、配列が後ろに結合されるか
  eq(
    mergePatchExt({array: [1]}, {array: [2]}, null),
    {array: [1, 2]}
  ),

  // パス指定で対象の配列だけ連結
  eq(
    mergePatchExt({arr1: [1], arr2: [1]}, {arr1: [2], arr2: [2]}, ["arr1"]),
    {arr1: [1, 2], arr2: [2]}
  ),

  // onNullの挙動

  // target側にkeyがある状態で、onNullのそれぞれのパターン
  eq( // delete
    mergePatchExt({key: 0}, {key: null}, onNull="delete"),
    {}
  ),
  eq( // keep
    mergePatchExt({key: 0}, {key: null}, onNull="keep"),
    {key: 0}
  ),
  eq( // set
    mergePatchExt({key: 0}, {key: null}, onNull="set"),
    {key: null}
  ),

  // target側にkeyがない状態で、onNullのそれぞれのパターン
  eq( // delete
    mergePatchExt({}, {key: null}, onNull="delete"),
    {}
  ),
  eq( // keep
    mergePatchExt({}, {key: null}, onNull="keep"),
    {}
  ),
  eq( // set
    mergePatchExt({}, {key: null}, onNull="set"),
    {key: null}
  ),

  // failOnTypeMismatchの挙動

  // failOnTypeMismatchがtrueなときの挙動
  eq( // target側がnull
    mergePatchExt({key: null}, {key: "a"}, failOnTypeMismatch=true),
    {key: 'a'}
  ),
]
