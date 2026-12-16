port module Ports exposing (SyncFilters, Viewport, copyToClipboard, onViewport, saveTheme, syncFilters)


type alias SyncFilters =
    { provider : String
    , search : String
    , vision : Bool
    , audio : Bool
    , card : Bool
    }


port syncFilters : SyncFilters -> Cmd msg


type alias Viewport =
    { scrollY : Float
    , width : Float
    , height : Float
    , catalogTop : Float
    }


port copyToClipboard : String -> Cmd msg


port saveTheme : String -> Cmd msg


port onViewport : (Viewport -> msg) -> Sub msg
