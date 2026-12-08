port module Ports exposing (copyToClipboard, incomingFind, incomingScroll, saveTheme)


port copyToClipboard : String -> Cmd msg


port saveTheme : String -> Cmd msg


port incomingFind : (String -> msg) -> Sub msg


port incomingScroll : ({ y : Float, width : Float, height : Float, catalogTop : Float, sticky : Float, tableY : Float, tableH : Float } -> msg) -> Sub msg
