port module Ports exposing (Viewport, copyToClipboard, onViewport, saveTheme)


type alias Viewport =
    { scrollY : Float
    , width : Float
    , height : Float
    , catalogTop : Float
    }


port copyToClipboard : String -> Cmd msg


port saveTheme : String -> Cmd msg


port onViewport : (Viewport -> msg) -> Sub msg
